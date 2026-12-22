$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$workspace = Split-Path -Parent $root
$python = 'C:/Users/Administrator/.cache/codex-runtimes/codex-primary-runtime/dependencies/python/python.exe'
if (!(Test-Path $python)) { $python = (Get-Command python -ErrorAction Stop).Source }
$env:PYTHONPATH = Join-Path $workspace 'artifacts/board-tools'
$listening = Get-NetTCPConnection -LocalPort 18765 -State Listen -ErrorAction SilentlyContinue
if (!$listening) {
  Start-Process -FilePath $python -ArgumentList @('-u', ('"' + (Join-Path $root 'server.py') + '"')) -WorkingDirectory $workspace -WindowStyle Hidden -RedirectStandardOutput (Join-Path $workspace 'artifacts/device-console.stdout.log') -RedirectStandardError (Join-Path $workspace 'artifacts/device-console.stderr.log') | Out-Null
  Start-Sleep -Seconds 1
}
Start-Process 'http://127.0.0.1:18765/'
