#Requires -RunAsAdministrator
param([string]$Package)
$ErrorActionPreference = 'Stop'
trap {
    Write-Host "::error::Windows service check failed at $($_.InvocationInfo.ScriptLineNumber) - $($_.Exception.Message) $($_.ScriptStackTrace -replace '[\r\n]+',' ')"
    exit 1
}
$folder = Join-Path $env:ProgramData 'PulseHub'
if ($env:PULSEHUB_TEST_RUNNER -ne 'github-hosted' -or (Test-Path $folder) -or (Get-Service PulseHubAgent -ErrorAction SilentlyContinue)) { throw 'Requires a clean hosted runner' }

$local = Join-Path $Package "Agent's own folder"
New-Item -ItemType Directory -Path $local | Out-Null
$exe = Join-Path $local 'agent.exe'
$config = Join-Path $local 'agent.json'
$credential = Join-Path $Package 'agent.json'
Copy-Item "$PSScriptRoot\..\build\pulse-agent-windows-amd64.exe" -Destination $exe
Copy-Item $credential -Destination $config
$hash = (Get-FileHash $config).Hash

Copy-Item "$PSScriptRoot\..\deploy\Start-Agent.cmd" -Destination $local
Copy-Item "$PSScriptRoot\..\deploy\Install-Agent.cmd" -Destination $local
& (Join-Path $local 'Start-Agent.cmd') -once
if ($LASTEXITCODE -or (Get-Service PulseHubAgent -ErrorAction SilentlyContinue)) { throw 'Foreground check failed' }
$ErrorActionPreference = 'Continue'
$result = & (Join-Path $local 'Install-Agent.cmd') -quiet 2>&1
$ErrorActionPreference = 'Stop'
if ($LASTEXITCODE) {
    $events = Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='PulseHubAgent'} -MaxEvents 2 -ErrorAction SilentlyContinue
    throw "Installation failed. $result $($events.Message)"
}

function Assert-Installed {
    $svc = Get-CimInstance Win32_Service -Filter "Name='PulseHubAgent'"
    if ($svc.State -ne 'Running' -or $svc.StartMode -ne 'Auto' -or $svc.StartName -ne 'NT AUTHORITY\LocalService') { throw 'Incorrect service settings' }
    if ($svc.PathName -ne ('"' + $exe + '" -service -config "' + $config + '"')) { throw 'Wrong service path' }
    if ((Get-FileHash $config).Hash -ne $hash) { throw 'Device identity changed' }
    if (Test-Path $folder) { throw 'Unexpected ProgramData copy' }
    Start-Sleep -Seconds 3
}
Assert-Installed
Restart-Service -Name PulseHubAgent
Assert-Installed
& $exe uninstall
if ($LASTEXITCODE -or !(Test-Path $exe) -or (Get-Service PulseHubAgent -ErrorAction SilentlyContinue) -or (Get-FileHash $config).Hash -ne $hash) { throw 'Unexpected uninstall result' }
Write-Host 'Foreground reporting, service installation, restart and uninstall passed.'
