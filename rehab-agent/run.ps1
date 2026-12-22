$envFile = Join-Path $PSScriptRoot '.env'
if (Test-Path $envFile) {
  Get-Content $envFile | ForEach-Object {
    $line = $_.Trim()
    if ($line -and -not $line.StartsWith('#')) {
      $parts = $line -split '=', 2
      if ($parts.Count -eq 2) { [Environment]::SetEnvironmentVariable($parts[0].Trim(), $parts[1].Trim(), 'Process') }
    }
  }
}
python -c "import sys,uvicorn; sys.path.insert(0, r'$PSScriptRoot'); uvicorn.run('app.main:app', host='127.0.0.1', port=8101, reload=True)"
