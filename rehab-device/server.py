"""Loopback device console with authenticated, verified platform training bridge."""
import argparse
import json
import secrets
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlsplit

from transport import BoardConnection, DeviceError
from speech import SpeechService, SpeechError
from training import TrainingService
from platform_client import PlatformError
from training_http import training_request

ROOT = Path(__file__).resolve().parent / "web"


class DebugServer(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, address):
        super().__init__(address, Handler)
        self.board = None
        self.device_lock = threading.Lock()
        self.csrf = secrets.token_urlsafe(32)
        self.speech = SpeechService()
        self.training = TrainingService()

    def server_close(self):
        self.speech.close()
        if self.board:
            self.board.close()
        super().server_close()


class Handler(BaseHTTPRequestHandler):
    def setup(self):
        super().setup()
        self.connection.settimeout(12)

    def log_message(self, *_):
        pass  # Do not persist submitted patient dialogue or request bodies.

    def send(self, status, content, content_type="application/json; charset=utf-8"):
        if isinstance(content, (dict, list)):
            content = json.dumps(content, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(content)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
        try:
            self.end_headers()
            self.wfile.write(content)
        except (ConnectionResetError, ConnectionAbortedError, BrokenPipeError):
            # Navigation can close the socket after a saved operation completes.
            # Do not attempt a second error response on the disconnected socket.
            self.close_connection = True

    def fail(self, status, code, message):
        self.send(status, {"error": {"code": code, "message": message}})

    def valid_host(self):
        return self.headers.get("Host") in {
            f"127.0.0.1:{self.server.server_port}", f"localhost:{self.server.server_port}"}

    def do_GET(self):
        if not self.valid_host():
            return self.fail(403, "invalid_host", "只允许本机访问")
        path = urlsplit(self.path).path
        if path == "/v1/ports":
            from serial.tools import list_ports
            return self.send(200, {"data": [{"name": p.device, "label": p.description}
                                          for p in list_ports.comports() if p.vid == 0x303A]})
        files = {"/": ("training.html", "text/html; charset=utf-8"),
                 "/debug": ("index.html", "text/html; charset=utf-8"),
                 "/app.js": ("app.js", "text/javascript; charset=utf-8"),
                 "/speech-input.js": ("speech-input.js", "text/javascript; charset=utf-8"),
                 "/style.css": ("style.css", "text/css; charset=utf-8")}
        for name in ('training.js','training-view.js','board.js','player.js'):
            files['/'+name]=(name,'text/javascript; charset=utf-8')
        files['/training.css']=('training.css','text/css; charset=utf-8')
        if path not in files:
            return self.fail(404, "not_found", "页面不存在")
        name, mime = files[path]
        content = (ROOT / name).read_bytes()
        if name in {"index.html","training.html"}:
            content = content.replace(b"__CSRF_TOKEN__", self.server.csrf.encode())
        self.send(200, content, mime)

    def do_POST(self):
        origin = self.headers.get("Origin")
        allowed = {f"http://127.0.0.1:{self.server.server_port}", f"http://localhost:{self.server.server_port}"}
        if not self.valid_host() or origin not in allowed or not secrets.compare_digest(
                self.headers.get("X-Device-Token", ""), self.server.csrf):
            return self.fail(403, "forbidden", "请从本机调试页面操作")
        try:
            size = int(self.headers.get("Content-Length", "0"))
            if size < 2 or size > 24576:
                return self.fail(413, "invalid_size", "请求为空或过长")
            payload = json.loads(self.rfile.read(size))
            if not isinstance(payload, dict):
                raise ValueError("请求必须是对象")
            if self.path.startswith('/v1/speech/'):
                return self.process_speech(payload)
            if self.path.startswith('/v1/training/'):
                return training_request(self,payload)
            if not self.server.device_lock.acquire(blocking=False):
                return self.fail(409, "busy", "板子正在处理上一条操作，请稍后重试")
            try:
                self.process_post(payload)
            finally:
                self.server.device_lock.release()
        except (ValueError, UnicodeDecodeError, TypeError) as error:
            self.fail(400, "invalid_request", str(error))
        except DeviceError as error:
            self.fail(503, "device_error", str(error))
        except SpeechError as error:
            self.fail(error.status, error.code, str(error))
        except PlatformError as error:
            self.fail(error.status,error.code,str(error))
        except OSError:
            self.fail(503, "io_error", "设备通信失败，请检查连接")

    def process_speech(self, payload):
        if self.path == '/v1/speech/start':
            if payload:
                raise ValueError('语音开始请求不能包含额外参数')
            return self.send(200, {'data': self.server.speech.start()})
        if self.path not in {'/v1/speech/poll', '/v1/speech/stop'}:
            return self.fail(404, 'not_found', '语音操作不存在')
        if set(payload) != {'id'} or not isinstance(payload['id'], str):
            raise ValueError('语音会话无效，请重新开始')
        operation = self.server.speech.poll if self.path.endswith('/poll') else self.server.speech.stop
        self.send(200, {'data': operation(payload['id'])})

    def process_post(self, payload):
        if self.path == "/v1/connections":
            if set(payload) != {"port"} or not isinstance(payload["port"], str):
                raise ValueError("请选择设备串口")
            if self.server.board:
                self.server.board.close()
                self.server.board = None
            self.server.board = BoardConnection.connect(payload["port"])
            return self.send(200, {"data": self.server.board.command("ping")})
        if self.path != "/v1/commands":
            return self.fail(404, "not_found", "操作不存在")
        kind = payload.pop("type", "")
        if not isinstance(kind, str) or kind not in {"display", "page", "status", "clear", "ping"}:
            raise ValueError("不支持该操作")
        if not self.server.board:
            return self.fail(409, "not_connected", "请先连接板子")
        self.send(200, {"data": self.server.board.command(kind, **payload)})


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=18765)
    args = parser.parse_args()
    with DebugServer(("127.0.0.1", args.port)) as server:
        print(f"Device display console: http://127.0.0.1:{args.port}", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
