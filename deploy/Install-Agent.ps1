# Run from the extracted Windows package as Administrator.
#Requires -RunAsAdministrator
$ErrorActionPreference = 'Stop'
$Directory = Join-Path $env:ProgramData 'PulseHub'
$exe = Join-Path $Directory "pulse-agent-windows-amd64.exe"
$config = Join-Path $Directory "agent.json"
$source = Join-Path $PSScriptRoot 'pulse-agent-windows-amd64.exe'
$credential = Join-Path $PSScriptRoot 'agent.json'
if (!(Test-Path -LiteralPath $source -PathType Leaf) -or !(Test-Path -LiteralPath $credential -PathType Leaf)) { throw 'Missing agent or agent.json in the extracted package' }
if (Get-ScheduledTask -TaskName "PulseHub Agent" -ErrorAction SilentlyContinue) { throw 'Task already exists' }
if (Test-Path -LiteralPath $Directory) { throw "Already exists: $Directory. Check the existing installation." }
New-Item -ItemType Directory -Path $Directory -ErrorAction Stop | Out-Null
icacls.exe $Directory /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-19:(OI)(CI)RX' | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Could not secure the installation directory' }
Copy-Item -LiteralPath $source -Destination $exe
Copy-Item -LiteralPath $credential -Destination $config
$action = New-ScheduledTaskAction -Execute $exe -Argument ('-config "' + $config + '"')
$trigger = New-ScheduledTaskTrigger -AtStartup
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 10 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
$principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-19' -LogonType ServiceAccount
Register-ScheduledTask -TaskName "PulseHub Agent" -Action $action -Trigger $trigger -Settings $settings -Principal $principal
Start-ScheduledTask -TaskName "PulseHub Agent"
