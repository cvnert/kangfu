$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$workspace = Split-Path -Parent $root
$cli = 'D:/arduino idea/resources/app/lib/backend/resources/arduino-cli.exe'
if (!(Test-Path $cli)) { $cli = (Get-Command arduino-cli -ErrorAction Stop).Source }
& $cli compile --fqbn 'esp32:esp32:esp32s3:USBMode=hwcdc,CDCOnBoot=cdc,PSRAM=opi,FlashSize=16M,PartitionScheme=default' --config-file 'C:/Users/Administrator/.arduinoIDE/arduino-cli.yaml' --libraries (Join-Path $workspace 'artifacts/firmware-libraries') --build-path (Join-Path $workspace 'artifacts/device-build') (Join-Path $root 'firmware/ReplyDisplay')
if ($LASTEXITCODE -ne 0) { throw 'Firmware compilation failed' }
