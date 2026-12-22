"""Optional real-model regression; synthetic fixtures only, never opens a microphone."""
import json
import os
from pathlib import Path
import subprocess
import sys
import queue
import threading
import unittest

ROOT = Path(__file__).resolve().parents[2]


@unittest.skipUnless(os.environ.get('REHAB_SPEECH_INTEGRATION') == '1', 'requires installed local model and synthetic WAV')
class AccuracyRegressionTests(unittest.TestCase):
    def check_interactive_startup(self, close_pipe=False):
        # Exercise main's real dependency/model loading with the control pipe open.
        # Replace only capture: this regression must never record from the user's mic.
        code = """
import threading
import sensevoice_worker as worker
def capture(pipeline, stop):
    worker.emit('ready', device='Startup regression')
    stop.wait(10)
    worker.emit('done', reason='stopped')
worker.microphone = capture
raise SystemExit(worker.main())
"""
        env = dict(os.environ, PYTHONPATH=str(ROOT/'rehab-device'))
        process = subprocess.Popen([sys.executable, '-u', '-c', code],
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                   stderr=subprocess.PIPE, text=True, encoding='utf-8', env=env)
        events = queue.Queue()
        def read_events():
            for line in process.stdout:
                events.put(json.loads(line))
        reader = threading.Thread(target=read_events, daemon=True)
        reader.start()
        try:
            seen = []
            while not seen or seen[-1]['type'] != 'ready':
                try:
                    seen.append(events.get(timeout=6))
                except queue.Empty:
                    self.fail('Worker stalled before ready while its stop pipe remained open')
            if close_pipe:
                process.stdin.close()
            else:
                process.stdin.write('stop\n')
                process.stdin.flush()
            self.assertEqual(process.wait(timeout=4), 0)
            reader.join(timeout=2)
            self.assertEqual(events.get(timeout=1)['type'], 'done')
            self.assertIn('loading', [event['type'] for event in seen])
        finally:
            if process.poll() is None:
                process.kill()
            process.wait(timeout=3)
            reader.join(timeout=2)
            for stream in (process.stdin, process.stdout, process.stderr):
                stream.close()

    def test_interactive_startup_loads_model_before_stop_command(self):
        self.check_interactive_startup()

    def test_parent_pipe_close_stops_interactive_worker(self):
        self.check_interactive_startup(close_pipe=True)

    def test_recognizes_drinking_water_without_homophone_replacement(self):
        run = subprocess.run([sys.executable, str(ROOT/'rehab-device/sensevoice_worker.py'),
                              '--wave', str(ROOT/'artifacts/speech-probe.wav')],
                             capture_output=True, text=True, encoding='utf-8', timeout=30)
        self.assertEqual(run.returncode, 0, run.stderr)
        events = [json.loads(line) for line in run.stdout.splitlines()]
        text = ''.join(e['text'] for e in events if e['type'] == 'result')
        self.assertIn('喝水', text)
        self.assertIn('右手没有力气', text)
        self.assertNotIn('和谁', text)
        self.assertEqual(events[-1]['type'], 'done')

    def test_silence_does_not_invent_words(self):
        from speech_engine import SpeechPipeline, np
        pipeline = SpeechPipeline()
        texts = []
        for _ in range(30):
            texts.extend(pipeline.feed(np.zeros(1600, dtype=np.float32)))
        texts.extend(pipeline.finish())
        self.assertEqual(texts, [])

    def test_low_background_noise_does_not_invent_words(self):
        from speech_engine import SpeechPipeline, np
        pipeline = SpeechPipeline()
        rng = np.random.default_rng(721)
        texts = []
        for _ in range(30):
            texts.extend(pipeline.feed(rng.normal(0, 0.001, 1600).astype(np.float32)))
        texts.extend(pipeline.finish())
        self.assertEqual(texts, [])

    def test_final_flush_keeps_short_sentence_at_stop(self):
        import wave
        from speech_engine import SpeechPipeline, np
        pipeline = SpeechPipeline()
        with wave.open(str(ROOT/'artifacts/speech-benchmark/v0-s4.wav')) as source:
            samples = np.frombuffer(source.readframes(source.getnframes()), dtype=np.int16).astype(np.float32)/32768
        # Remove trailing TTS silence: finishing must still flush the last phrase.
        nonzero = np.flatnonzero(np.abs(samples) > 0.002)
        samples = samples[:nonzero[-1]+1]
        texts = []
        for offset in range(0, len(samples), 1600):
            texts.extend(pipeline.feed(samples[offset:offset+1600]))
        texts.extend(pipeline.finish())
        self.assertIn('没有持续疼痛', ''.join(texts))

    def test_microphone_flow_transcribes_and_closes_input_before_done(self):
        import contextlib
        import io
        import threading
        import types
        import wave
        from unittest.mock import patch
        from speech_engine import SpeechPipeline, np
        from sensevoice_worker import microphone
        stop = threading.Event()
        closed = []
        with wave.open(str(ROOT/'artifacts/speech-probe.wav')) as source:
            samples = np.frombuffer(source.readframes(source.getnframes()), dtype=np.int16).astype(np.float32)/32768

        class InputFixture:
            def __init__(self, **kwargs):
                self.callback = kwargs['callback']

            def __enter__(self):
                for offset in range(0, len(samples), 1600):
                    data = samples[offset:offset+1600].reshape(-1, 1)
                    self.callback(data, len(data), None, types.SimpleNamespace(input_overflow=False))
                stop.set()
                return self

            def __exit__(self, *args):
                closed.append(True)

        device = types.SimpleNamespace(query_devices=lambda **_: {'name':'Synthetic input'}, InputStream=InputFixture)
        output = io.StringIO()
        with patch.dict(sys.modules, {'sounddevice':device}), contextlib.redirect_stdout(output):
            microphone(SpeechPipeline(), stop)
        events = [json.loads(line) for line in output.getvalue().splitlines()]
        self.assertEqual(closed, [True])
        self.assertIn('喝水', ''.join(e['text'] for e in events if e['type'] == 'result'))
        self.assertFalse(any(e['type'] == 'error' for e in events))
        self.assertEqual(events[-1]['type'], 'done')
