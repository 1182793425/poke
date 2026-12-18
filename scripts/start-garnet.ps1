param(
  [string]$Executable = 'D:\net10.0\GarnetServer.exe',
  [int]$Port = 6379
)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$runtimeRoot = Join-Path $projectRoot '.tools\dotnet'
if (-not (Test-Path -LiteralPath $Executable)) { throw "Garnet executable not found: $Executable" }
if (Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue) {
  Write-Output "Port $Port is already listening; no second process started."
  exit 0
}
if (Test-Path -LiteralPath (Join-Path $runtimeRoot 'dotnet.exe')) { $env:DOTNET_ROOT = $runtimeRoot }
$stateRoot = Join-Path $projectRoot '.tools\garnet'
New-Item -ItemType Directory -Path $stateRoot -Force | Out-Null
$process = Start-Process -FilePath $Executable -ArgumentList @('--bind','127.0.0.1','--port',"$Port",'--memory','128m','--index','16m','--page','4m') -WorkingDirectory $stateRoot -WindowStyle Hidden -RedirectStandardOutput (Join-Path $projectRoot '.tools\garnet.stdout.log') -RedirectStandardError (Join-Path $projectRoot '.tools\garnet.stderr.log') -PassThru
$process.Id | Set-Content -LiteralPath (Join-Path $projectRoot '.tools\garnet.pid')
$deadline = (Get-Date).AddSeconds(15)
do {
  if (Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Where-Object OwningProcess -EQ $process.Id) { Write-Output "Garnet ready at 127.0.0.1:$Port (PID $($process.Id))"; exit 0 }
  $process.Refresh()
  if ($process.HasExited) { throw 'Garnet exited; inspect .tools/garnet.stderr.log' }
  Start-Sleep -Milliseconds 200
} while ((Get-Date) -LT $deadline)
throw 'Garnet startup timed out; inspect .tools/garnet.stdout.log'
