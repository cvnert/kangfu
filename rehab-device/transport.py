"""Bounded serial transport. Only a matching device acknowledgment means success."""
import json
import threading
import time
import uuid

from protocol import make_request, text_hash


class DeviceError(Exception):
    pass


class BoardConnection:
    def __init__(self, port):
        self.port = port
        self.lock = threading.Lock()

    @classmethod
    def connect(cls, name):
        import serial
        from serial.tools import list_ports
        ports = {p.device for p in list_ports.comports() if p.vid == 0x303A}
        if name not in ports:
            raise DeviceError("没有找到该 ESP32 串口，请检查 USB 连接")
        try:
            port = serial.Serial(port=None, baudrate=115200, timeout=0.25, write_timeout=5)
            port.dtr = False
            port.rts = False
            port.port = name
            port.open()
        except serial.SerialException as error:
            raise DeviceError("无法打开串口，请关闭 Arduino 串口监视器或其他占用程序") from error
        board = cls(port)
        try:
            result = board.command("ping")
            if result.get("firmware") != "rehab-display-1.0" or not result.get("display_ready"):
                raise DeviceError("板子未运行中文显示固件，或屏幕初始化失败")
        except Exception:
            board.close()
            raise
        return board

    def close(self):
        with self.lock:
            self.port.close()

    def command(self, kind, **fields):
        request_id = uuid.uuid4().hex
        wire = make_request(kind, request_id, **fields)
        with self.lock:
            if not self.port.is_open:
                raise DeviceError("板子已断开，请重新连接")
            try:
                if self.port.write(wire) != len(wire):
                    raise DeviceError("串口写入不完整，请重新连接后重试")
                self.port.flush()
                result = self._response(request_id)
                if kind == "capture":
                    return self._capture(result)
                if kind == "display" and (result.get("text_hash") != text_hash(fields["text"])
                                           or result.get("text_bytes") != len(fields["text"].encode("utf-8"))):
                    raise DeviceError("板子文字校验不一致，请重试")
                return result
            except OSError as error:
                raise DeviceError("串口连接中断，请检查 USB 后重新连接") from error

    def _response(self, request_id):
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            raw = self.port.readline(32768)
            if not raw:
                continue
            try:
                response = json.loads(raw)
            except (ValueError, UnicodeDecodeError):
                continue  # Boot ROM logs are not protocol messages.
            if not isinstance(response, dict) or response.get("id") != request_id:
                continue
            if response.get("v") != 1:
                raise DeviceError("板子协议版本不匹配")
            if response.get("ok") is not True:
                code = response.get("error", {}).get("code", "unknown")
                raise DeviceError("板子拒绝操作：" + str(code))
            return response
        raise DeviceError("8 秒内未收到板子回执，请检查固件、USB 或串口占用")

    def _capture(self, header):
        if header.get("type") != "framebuffer" or header.get("bytes") != 460800:
            raise DeviceError("屏幕回读格式错误")
        output = bytearray()
        deadline = time.monotonic() + 40
        while len(output) < 460800 and time.monotonic() < deadline:
            output.extend(self.port.read(min(8192, 460800 - len(output))))
        if len(output) != 460800:
            self.port.close()
            raise DeviceError("屏幕回读不完整，连接已关闭，请重连")
        return bytes(output)
