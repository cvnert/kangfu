"""Click-triggered microphone worker; bounded memory, no recorded files or cloud calls."""
import argparse
import json
import os
import queue
import sys
import threading
import time
import wave

OUTPUT_LOCK = threading.Lock()


def wait_for_stop(stop):
    try:
        # Never block on stdin while native dependencies initialize on Windows.
        # Nonblocking pipes are supported on Windows starting with Python 3.12.
        fd = sys.stdin.fileno()
        os.set_blocking(fd, False)
        while not stop.is_set():
            try:
                data = os.read(fd, 64)
                if not data or b'\n' in data:
                    break
            except BlockingIOError:
                stop.wait(0.05)
    finally:
        # EOF also closes capture if the parent process exits.
        stop.set()


def emit(kind, **fields):
    with OUTPUT_LOCK:
        print(json.dumps({'type': kind, **fields}, ensure_ascii=False), flush=True)


def results(texts):
    for text in texts:
        emit('result', text=text)


def read_wave(path, pipeline):
    import numpy as np
    with wave.open(path, 'rb') as source:
        if (source.getnchannels(), source.getsampwidth(), source.getframerate()) != (1, 2, 16000):
            raise ValueError('Fixture must be mono PCM16 / 16kHz')
        if source.getnframes() > 16000 * 60:
            raise ValueError('Fixture exceeds 60 seconds')
        emit('ready', device='合成音频测试', engine='SenseVoice')
        while data := source.readframes(1600):
            results(pipeline.feed(np.frombuffer(data, dtype=np.int16).astype(np.float32) / 32768))
    emit('processing')
    results(pipeline.finish())
    emit('done', reason='ended')


class MicrophoneCapture:
    def __init__(self, stop, max_seconds=60):
        self.stop = stop
        self.max_seconds = max_seconds
        self.finished = threading.Event()
        self.audio = queue.Queue(maxsize=64)  # Up to 6.4 s while a phrase is being decoded.
        self.error = ''
        self.reason = 'stopped'
        self.last_meter = 0
        self.clipped = False

    def callback(self, data, frames, timing, status):
        import numpy as np
        if self.stop.is_set():
            return
        if status.input_overflow:
            self.error = 'audio_overflow'
            self.stop.set()
            return
        try:
            self.audio.put_nowait(data[:, 0].copy())
        except queue.Full:
            self.error = 'audio_overflow'
            self.stop.set()
            return
        now = time.monotonic()
        if now - self.last_meter >= 0.15:
            rms = float(np.sqrt(np.mean(data * data)))
            level = int(np.clip((20 * np.log10(max(rms, 1e-6)) + 60) / 60 * 100, 0, 100))
            emit('level', value=level)
            self.last_meter = now
        if not self.clipped and float(np.mean(np.abs(data) >= 0.98)) > 0.01:
            self.clipped = True
            emit('warning', message='麦克风声音过大，可能影响识别。请稍微离远一点或降低输入音量。')

    def run(self):
        try:
            import sounddevice as sd
            if self.stop.is_set():
                return
            device = sd.query_devices(kind='input')['name']
            with sd.InputStream(samplerate=16000, channels=1, dtype='float32',
                                blocksize=1600, callback=self.callback):
                emit('ready', engine='SenseVoice', device=device)
                if not self.stop.wait(self.max_seconds):
                    self.reason = 'limit'
                    self.stop.set()
        except ImportError:
            self.error = 'dependencies'
        except Exception:
            self.error = 'microphone'
        finally:
            # The stream closes before final decoding, so stop never keeps recording.
            self.finished.set()
            emit('processing')


def microphone(pipeline, stop):
    capture = MicrophoneCapture(stop)
    thread = threading.Thread(target=capture.run, daemon=True)
    thread.start()
    try:
        while not capture.finished.is_set() or not capture.audio.empty():
            try:
                chunk = capture.audio.get(timeout=0.2)
            except queue.Empty:
                continue
            results(pipeline.feed(chunk))
        if capture.error:
            emit('error', code=capture.error)
            return
        results(pipeline.finish())
        emit('done', reason=capture.reason)
    finally:
        stop.set()
        thread.join(timeout=2)


def main():
    sys.stdout.reconfigure(encoding='utf-8')
    parser = argparse.ArgumentParser()
    parser.add_argument('--wave', help='Offline fixture only, never exposed through HTTP')
    args = parser.parse_args()
    stop = threading.Event()
    if not args.wave:
        threading.Thread(target=wait_for_stop, args=(stop,), daemon=True).start()
    try:
        emit('loading', engine='SenseVoice')
        from speech_engine import SpeechPipeline
        pipeline = SpeechPipeline()
        if args.wave:
            read_wave(args.wave, pipeline)
        elif stop.is_set():
            emit('done', reason='stopped')
        else:
            microphone(pipeline, stop)
    except ImportError:
        emit('error', code='dependencies')
        return 1
    except FileNotFoundError:
        emit('error', code='model_missing')
        return 1
    except Exception as error:
        emit('error', code='recognizer')
        print(type(error).__name__, file=sys.stderr)  # No audio, transcript or private path.
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
