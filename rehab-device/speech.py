"""Click-to-start local SenseVoice sessions; audio stays in memory on this PC."""
import json
from pathlib import Path
import secrets
import subprocess
import sys
import threading
import time

MESSAGES = {
    'unavailable': '无法启动本机中文识别，请检查本机语音运行环境。',
    'microphone': '无法打开电脑默认麦克风。请在 Windows 设置中检查输入设备，并允许桌面应用访问麦克风。',
    'recognizer': '中文识别未能完成，请重试；若仍失败，请检查本机模型文件。',
    'model_missing': '中文识别模型缺失，请运行 rehab-device/setup-speech.ps1 安装模型。',
    'dependencies': '本机语音依赖缺失，请运行 rehab-device/setup-speech.ps1 安装依赖。',
    'audio_overflow': '电脑处理声音不及时，本次音频可能不完整。请关闭占用较高的程序后重试。',
    'worker_failed': '本机语音识别意外结束，请重试。',
    'timeout': '语音处理超时，已停止录音，请重试。',
}


class SpeechError(Exception):
    def __init__(self, code, message, status=503):
        super().__init__(message)
        self.code, self.status = code, status


class SpeechService:
    def __init__(self, command=None, lease_seconds=10, max_seconds=70):
        self.command = command
        self.lease_seconds, self.max_seconds = lease_seconds, max_seconds
        self.lock = threading.RLock()
        self.session = None

    def _command(self):
        if self.command:
            return self.command
        return [sys.executable, '-u', str(Path(__file__).with_name('sensevoice_worker.py'))]

    def start(self):
        with self.lock:
            if self.session and self.session['process'].poll() is None:
                raise SpeechError('speech_busy', '已有语音输入正在进行，请先停止。', 409)
            try:
                process = subprocess.Popen(self._command(), stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                           stderr=subprocess.DEVNULL, text=True, encoding='utf-8', errors='replace',
                                           creationflags=getattr(subprocess, 'CREATE_NO_WINDOW', 0))
            except OSError as error:
                raise SpeechError('unavailable', MESSAGES['unavailable']) from error
            now = time.monotonic()
            session = {'id': secrets.token_urlsafe(24), 'process': process, 'state': 'starting',
                       'text': '', 'level': 0, 'reason': '', 'error': '', 'started': now,
                       'heartbeat': now, 'stop_at': None, 'engine': 'SenseVoice', 'device': '', 'warning': ''}
            self.session = session
            threading.Thread(target=self._read, args=(session,), daemon=True).start()
            threading.Thread(target=self._watch, args=(session,), daemon=True).start()
            return self._snapshot(session)

    def _get(self, session_id):
        if not isinstance(session_id, str) or not self.session or session_id != self.session['id']:
            raise SpeechError('speech_not_found', '本次语音输入已失效，请重新开始。', 404)
        return self.session

    def poll(self, session_id):
        with self.lock:
            session = self._get(session_id)
            session['heartbeat'] = time.monotonic()
            return self._snapshot(session)

    def stop(self, session_id):
        with self.lock:
            session = self._get(session_id)
            self._stop(session)
            return self._snapshot(session)

    def _stop(self, session):
        if session['stop_at'] is not None or session['process'].poll() is not None:
            return
        session['stop_at'] = time.monotonic()
        if session['state'] not in {'done', 'error'}:
            session['state'] = 'stopping'
        try:
            session['process'].stdin.write('stop\n')
            session['process'].stdin.flush()
        except (BrokenPipeError, OSError):
            session['reason'] = 'worker_exit'  # The reader finalizes and reports unexpected exits.

    def _snapshot(self, session):
        return {**{key: session[key] for key in ('id', 'state', 'text', 'level', 'reason', 'error', 'engine', 'device', 'warning')},
                'active': session['state'] not in {'done', 'error'}}

    def _read(self, session):
        process = session['process']
        try:
            for line in process.stdout:
                event = json.loads(line)
                with self.lock:
                    self._event(session, event)
        except (ValueError, OSError):
            with self.lock:
                session['state'], session['error'] = 'error', MESSAGES['worker_failed']
        finally:
            try:
                process.wait(timeout=2)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait(timeout=2)
            with self.lock:
                if session['state'] not in {'done', 'error'}:
                    session['state'], session['error'] = 'error', MESSAGES['worker_failed']
                session['level'] = 0
            process.stdout.close()
            process.stdin.close()

    def _event(self, session, event):
        kind = event.get('type')
        if kind == 'loading':
            if session['stop_at'] is None:
                session['state'] = 'loading'
        elif kind == 'ready':
            session['device'] = str(event.get('device', ''))[:128]
            if session['stop_at'] is None:
                session['state'] = 'listening'
        elif kind == 'processing' and session['state'] not in {'done', 'error'}:
            session['state'] = 'processing'
            session['level'] = 0
        elif kind == 'warning':
            session['warning'] = str(event.get('message', ''))[:200]
        elif kind == 'level':
            session['level'] = max(0, min(100, int(event.get('value', 0))))
        elif kind == 'result' and isinstance(event.get('text'), str):
            session['text'] = (session['text'] + '\n' + event['text']).strip()[:2000]
        elif kind == 'error':
            session['state'] = 'error'
            session['error'] = MESSAGES.get(event.get('code'), MESSAGES['worker_failed'])
        elif kind == 'done' and session['state'] != 'error':
            session['state'], session['reason'] = 'done', event.get('reason', 'stopped')

    def _watch(self, session):
        while session['process'].poll() is None:
            time.sleep(0.2)
            with self.lock:
                now = time.monotonic()
                if now - session['heartbeat'] > self.lease_seconds or now - session['started'] > self.max_seconds:
                    self._stop(session)
                if session['stop_at'] is not None and now - session['stop_at'] > 15:
                    session['state'], session['error'] = 'error', MESSAGES['timeout']
                    session['process'].kill()
                    return

    def close(self):
        with self.lock:
            session = self.session
            if session:
                self._stop(session)
        if session:
            try:
                session['process'].wait(timeout=4)
            except subprocess.TimeoutExpired:
                session['process'].kill()
                session['process'].wait(timeout=2)
