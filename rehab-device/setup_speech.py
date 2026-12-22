from pathlib import Path
from urllib.request import Request, urlopen
import hashlib
import json
import shutil
import tarfile
import time

ROOT = Path(__file__).resolve().parent.parent / 'artifacts'
BASE = 'https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/'
NAME = 'sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2024-07-17'
FILES = [
    (NAME+'.tar.bz2', '7d1efa2138a65b0b488df37f8b89e3d91a60676e416f515b952358d83dfd347e'),
    ('silero_vad.onnx', '9e2449e1087496d8d4caba907f23e0bd3f78d91fa552479bb9c23ac09cbb1fd6'),
]

def sha(path):
    with path.open('rb') as source:
        return hashlib.file_digest(source, 'sha256').hexdigest()

for name, digest in FILES:
    target = ROOT / 'asr-downloads' / name
    target.parent.mkdir(exist_ok=True)
    if not target.exists() or sha(target) != digest:
        partial = target.with_suffix('.part')
        started = time.monotonic()
        with urlopen(Request(BASE+name, headers={'User-Agent':'rehab-device-setup'}), timeout=30) as source, partial.open('wb') as out:
            while chunk := source.read(1024*1024):
                if time.monotonic() - started > 300:
                    raise TimeoutError('Model download timed out')
                out.write(chunk)
        if sha(partial) != digest:
            raise ValueError('SHA256 mismatch: '+name)
        partial.replace(target)
    print('Verified '+name, flush=True)

destination = ROOT/'speech-models'/NAME
destination.mkdir(parents=True,exist_ok=True)
with tarfile.open(ROOT/'asr-downloads'/(NAME+'.tar.bz2'),'r:bz2') as archive:
    for name in ['model.int8.onnx','tokens.txt','LICENSE','README.md']:
        member = archive.getmember(NAME+'/'+name)
        if not member.isfile() or member.size > 300_000_000:
            raise ValueError('Unexpected archive member')
        partial = destination/(name+'.part')
        with archive.extractfile(member) as source, partial.open('wb') as out:
            shutil.copyfileobj(source,out)
        partial.replace(destination/name)
shutil.copyfile(ROOT/'asr-downloads/silero_vad.onnx',ROOT/'speech-models/silero_vad.onnx')
manifest = [{'file':str(p.relative_to(ROOT/'speech-models')),'size':p.stat().st_size,'sha256':sha(p)} for p in destination.iterdir() if p.is_file()]
(ROOT/'speech-models/manifest.json').write_text(json.dumps(manifest,indent=2),encoding='utf-8')
print('Speech model installed and hashed.',flush=True)
