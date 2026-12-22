"""Local SenseVoice recognition with VAD; never rewrites recognized medical words."""
from pathlib import Path
import sys

ARTIFACTS = Path(__file__).resolve().parent.parent / 'artifacts'
DEPENDENCIES = ARTIFACTS / 'speech-tools'
if DEPENDENCIES.is_dir():
    sys.path.insert(0, str(DEPENDENCIES))

import numpy as np
import sherpa_onnx

MODEL_NAME = 'sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2024-07-17'
SAMPLE_RATE = 16000


class SpeechPipeline:
    def __init__(self, model_root=None):
        root = Path(model_root) if model_root else ARTIFACTS / 'speech-models'
        model, tokens, vad_model = root / MODEL_NAME / 'model.int8.onnx', root / MODEL_NAME / 'tokens.txt', root / 'silero_vad.onnx'
        if not all(p.is_file() for p in (model, tokens, vad_model)):
            raise FileNotFoundError('Local speech model is not installed')
        self.recognizer = sherpa_onnx.OfflineRecognizer.from_sense_voice(
            model=str(model), tokens=str(tokens), language='zh', use_itn=True,
            num_threads=2, debug=False, provider='cpu')
        config = sherpa_onnx.VadModelConfig()
        config.sample_rate = SAMPLE_RATE
        config.num_threads = 1
        config.silero_vad.model = str(vad_model)
        config.silero_vad.threshold = 0.5
        config.silero_vad.min_silence_duration = 0.7
        config.silero_vad.min_speech_duration = 0.25
        config.silero_vad.max_speech_duration = 15
        self.window = config.silero_vad.window_size
        self.vad = sherpa_onnx.VoiceActivityDetector(config, buffer_size_in_seconds=30)
        self.pending = np.empty(0, dtype=np.float32)

    def feed(self, samples):
        chunk = np.asarray(samples, dtype=np.float32).reshape(-1)
        combined = np.concatenate((self.pending, chunk))
        end = len(combined) // self.window * self.window
        for offset in range(0, end, self.window):
            self.vad.accept_waveform(combined[offset:offset+self.window])
        self.pending = combined[end:].copy()
        return self._results()

    def finish(self):
        if len(self.pending):
            self.vad.accept_waveform(np.pad(self.pending, (0, self.window-len(self.pending))))
            self.pending = np.empty(0, dtype=np.float32)
        self.vad.flush()
        return self._results()

    def _results(self):
        results = []
        while not self.vad.empty():
            samples = self.vad.front.samples
            stream = self.recognizer.create_stream()
            stream.accept_waveform(SAMPLE_RATE, samples)
            self.recognizer.decode_stream(stream)
            self.vad.pop()
            text = stream.result.text.strip()
            if text:
                results.append(text)
        return results
