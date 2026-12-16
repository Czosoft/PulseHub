#Requires -RunAsAdministrator
param([string]$Package)
$ErrorActionPreference = 'Stop'
trap {
    Write-Host "::error::Windows service check failed at $($_.InvocationInfo.ScriptLineNumber) - $($_.Exception.Message) $($_.ScriptStackTrace -replace '[\r\n]+',' ')"
    exit 1
}
$folder = Join-Path $env:ProgramData 'PulseHub'
$exe = Join-Path $folder 'pulse-agent-windows-amd64.exe'
$config = Join-Path $folder 'agent.json'
$name = 'PulseHub Agent'
if ($env:PULSEHUB_TEST_RUNNER -ne 'github-hosted' -or (Test-Path $folder) -or
    (Get-Service PulseHubAgent -ErrorAction SilentlyContinue) -or
    (Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue)) { throw 'Requires a clean hosted runner' }
Copy-Item "$PSScriptRoot\..\deploy\*.ps1" -Destination $Package
Copy-Item "$PSScriptRoot\..\build\pulse-agent-windows-amd64.exe" -Destination $Package
Set-Location $Package
function Get-ConfigHash([string]$Path) {
    $sha = [Security.Cryptography.SHA256]::Create()
    try { [BitConverter]::ToString($sha.ComputeHash([IO.File]::ReadAllBytes($Path))) }
    finally { $sha.Dispose() }
}
$hash = Get-ConfigHash (Join-Path $Package 'agent.json')
function Assert-Installed {
    $svc = Get-CimInstance Win32_Service -Filter "Name='PulseHubAgent'"
    if ($svc.State -ne 'Running' -or $svc.StartMode -ne 'Auto' -or $svc.StartName -ne 'NT AUTHORITY\LocalService') { throw 'Incorrect service settings' }
    if ((Get-ConfigHash $config) -ne $hash) { throw 'Device identity changed' }
    if (Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue) { throw 'Duplicate task' }
    Start-Sleep -Seconds 3
}
function Register-LegacyTask {
    $action = New-ScheduledTaskAction -Execute $exe -Argument ('-config "' + $config + '"')
    $principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-19' -LogonType ServiceAccount
    Register-ScheduledTask -TaskName $name -Action $action -Trigger (New-ScheduledTaskTrigger -AtStartup) -Principal $principal | Out-Null
    Start-ScheduledTask -TaskName $name
    Start-Sleep -Seconds 3
}
.\Install-Agent.ps1
Assert-Installed
Remove-Item -LiteralPath .\agent.json
.\Update-Agent.ps1
Assert-Installed
.\Uninstall-Agent.ps1
if ((Test-Path $exe) -or (Get-Service PulseHubAgent -ErrorAction SilentlyContinue) -or (Get-ConfigHash $config) -ne $hash) { throw 'Uninstall left service or lost configuration' }
Copy-Item .\pulse-agent-windows-amd64.exe -Destination $exe
Register-LegacyTask
# Force a failure after the executable swap and check rollback.
$scriptPath = Join-Path $Package 'Agent-Service.ps1'
$original = [IO.File]::ReadAllText($scriptPath)
[IO.File]::WriteAllText($scriptPath, $original.Replace('    Start-Service -Name $serviceName', "    throw 'Injected failure'"))
try {
    .\Update-Agent.ps1
    throw 'Expected migration to fail'
} catch {
    if ($_.Exception.Message -ne 'Injected failure') { throw }
} finally {
    [IO.File]::WriteAllText($scriptPath, $original)
}
Start-Sleep -Seconds 3
if ((Get-ScheduledTask -TaskName $name).State -ne 'Running' -or (Get-ConfigHash $config) -ne $hash) { throw 'Legacy task did not recover' }
.\Update-Agent.ps1
Assert-Installed
.\Uninstall-Agent.ps1 -RemoveConfig
if (Test-Path $folder) { throw 'Unexpected files after cleanup' }
Write-Host 'Install, update, uninstall, rollback, migration and config removal passed.'
