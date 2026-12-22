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
$env:REHAB_DATABASE_URL = if ($env:REHAB_DATABASE_URL) { $env:REHAB_DATABASE_URL } else { 'postgresql://postgres:postgres@127.0.0.1:5432/rehab_platform' }
go -C "$PSScriptRoot" run -buildvcs=false ./cmd/server
