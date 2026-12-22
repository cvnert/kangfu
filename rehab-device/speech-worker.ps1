param([string]$Wave = '')
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
try {
    Add-Type -AssemblyName System.Speech
    $source = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'speech-worker.cs'), [System.Text.Encoding]::UTF8)
    Add-Type -TypeDefinition $source -ReferencedAssemblies System.Speech,System.Web.Extensions
    [LocalDictation]::Run($Wave)
} catch {
    [Console]::WriteLine('{"type":"error","code":"recognizer"}')
    exit 1
}
