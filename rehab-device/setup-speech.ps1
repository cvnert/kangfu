$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$workspace = Split-Path -Parent $root
$python = 'C:/Users/Administrator/.cache/codex-runtimes/codex-primary-runtime/dependencies/python/python.exe'
if (!(Test-Path $python)) { $python = (Get-Command python -ErrorAction Stop).Source }
& $python -m pip install --upgrade --only-binary=:all: --target (Join-Path $workspace 'artifacts/speech-tools') -r (Join-Path $root 'requirements-speech.txt')
if ($LASTEXITCODE -ne 0) { throw 'Speech dependency installation failed.' }
& $python -u (Join-Path $root 'setup_speech.py')
if ($LASTEXITCODE -ne 0) { throw 'Speech model verification failed.' }
Write-Output 'Local Chinese speech is ready. No microphone was opened during setup.'
