#Requires -RunAsAdministrator
param([string]$Package)
$ErrorActionPreference = 'Stop'
trap {
    Write-Host "::error::Windows service check failed at $($_.InvocationInfo.ScriptLineNumber) - $($_.Exception.Message) $($_.ScriptStackTrace -replace '[\r\n]+',' ')"
    exit 1
}
$folder = Join-Path $env:ProgramData 'PulseHub'
$oldExe = Join-Path $folder 'pulse-agent-windows-amd64.exe'
$oldConfig = Join-Path $folder 'agent.json'
$name = 'PulseHub Agent'
if ($env:PULSEHUB_TEST_RUNNER -ne 'github-hosted' -or (Test-Path $folder) -or
    (Get-Service PulseHubAgent -ErrorAction SilentlyContinue) -or
    (Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue)) { throw 'Requires a clean hosted runner' }

$local = Join-Path $Package "Agent's own folder"
New-Item -ItemType Directory -Path $local | Out-Null
$exe = Join-Path $local 'agent.exe'
$config = Join-Path $local 'agent.json'
$credential = Join-Path $Package 'agent.json'
Copy-Item "$PSScriptRoot\..\build\pulse-agent-windows-amd64.exe" -Destination $exe
Copy-Item $credential -Destination $config
$hash = (Get-FileHash $config).Hash
function Invoke-AgentAction([string]$Operation) {
    $ErrorActionPreference = 'Continue'
    $output = & $exe $Operation 2>&1
    $ErrorActionPreference = 'Stop'
    if ($LASTEXITCODE) { throw "$Operation failed: $output" }
    Write-Host $output
}
function Assert-Installed {
    $svc = Get-CimInstance Win32_Service -Filter "Name='PulseHubAgent'"
    if ($svc.State -ne 'Running' -or $svc.StartMode -ne 'Auto' -or $svc.StartName -ne 'NT AUTHORITY\LocalService') { throw 'Incorrect service settings' }
    if ($svc.PathName -ne ('"' + $exe + '" -service -config "' + $config + '"')) { throw 'Wrong service path' }
    if ((Get-FileHash $config).Hash -ne $hash) { throw 'Device identity changed' }
    if (Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue) { throw 'Duplicate task' }
    if (@(Get-ChildItem -LiteralPath $local -Force).Count -ne 2) { throw 'Unexpected runtime files' }
    Start-Sleep -Seconds 3
}

# Invoke the exe from outside its folder. No scripts or ProgramData copy are needed.
Invoke-AgentAction install
Assert-Installed
if (Test-Path $folder) { throw 'Fresh install created a ProgramData copy' }
Invoke-AgentAction status
Invoke-AgentAction stop
Invoke-AgentAction start
Invoke-AgentAction restart
Assert-Installed
Invoke-AgentAction uninstall
if (!(Test-Path $exe) -or (Get-Service PulseHubAgent -ErrorAction SilentlyContinue) -or (Get-FileHash $config).Hash -ne $hash) { throw 'Unexpected uninstall result' }

# Reproduce the previous ProgramData installation, then migrate without a local config.
Copy-Item "$PSScriptRoot\..\deploy\*.ps1" -Destination $Package
Copy-Item $exe -Destination (Join-Path $Package 'pulse-agent-windows-amd64.exe')
& (Join-Path $Package 'Install-Agent.ps1')
Remove-Item -LiteralPath $config
Invoke-AgentAction migrate
Assert-Installed
Invoke-AgentAction uninstall
if ((Get-FileHash $oldConfig).Hash -ne $hash) { throw 'Original credential was overwritten' }

# An older scheduled task should be removed only after successful service startup.
$action = New-ScheduledTaskAction -Execute $oldExe -Argument ('-config "' + $oldConfig + '"')
$principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-19' -LogonType ServiceAccount
Register-ScheduledTask -TaskName $name -Action $action -Trigger (New-ScheduledTaskTrigger -AtStartup) -Principal $principal | Out-Null
Start-ScheduledTask -TaskName $name
Start-Sleep -Seconds 3
# Exercise the embedded script's rollback branch without a fault switch in the shipped exe.
$source = [IO.File]::ReadAllText((Join-Path $PSScriptRoot '..\cmd\agent\manage.ps1'))
$broken = $source.Replace('    Start-AgentService', "    throw 'Simulated startup failure'")
if ($broken -eq $source) { throw 'Cannot simulate a startup failure' }
$env:PULSEHUB_EXE = $exe
$env:PULSEHUB_ACTION = 'migrate'
try {
    & ([scriptblock]::Create($broken))
    throw 'Migration should have failed'
} catch {
    if ($_.Exception.Message -ne 'Simulated startup failure') { throw }
} finally {
    Remove-Item Env:PULSEHUB_EXE, Env:PULSEHUB_ACTION
}
Start-Sleep -Seconds 3
if ((Get-ScheduledTask -TaskName $name).State -ne 'Running') { throw 'Task not restored after failure' }
Invoke-AgentAction migrate
Assert-Installed
Invoke-AgentAction uninstall
Write-Host 'In-place install, stop/start/restart, uninstall, service and task migration passed.'
