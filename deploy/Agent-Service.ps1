#Requires -RunAsAdministrator
param(
    [Parameter(Mandatory)][ValidateSet('Install','Update','Uninstall')][string]$Action,
    [switch]$RemoveConfig
)
$ErrorActionPreference = 'Stop'
$serviceName = 'PulseHubAgent'
$taskName = 'PulseHub Agent'
$directory = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) 'PulseHub'
$binary = 'pulse-agent-windows-amd64.exe'
$exe = Join-Path $directory $binary
$config = Join-Path $directory 'agent.json'
$source = Join-Path $PSScriptRoot $binary
$command = '"' + $exe + '" -service -config "' + $config + '"'
$sc = Join-Path $env:SystemRoot 'System32\sc.exe'

function Invoke-ServiceControl {
    & $sc @args
    if ($LASTEXITCODE -ne 0) { throw "sc.exe failed ($LASTEXITCODE)" }
}

function Get-LegacyTask {
    Get-ScheduledTask -TaskPath '\' | Where-Object { $_.TaskName -eq $taskName }
}

function Wait-AgentExit {
    $deadline = [DateTime]::UtcNow.AddSeconds(20)
    while (Test-Path -LiteralPath $exe) {
        try {
            [IO.File]::Open($exe, 'Open', 'ReadWrite', 'None').Dispose()
            return
        } catch [IO.IOException] {
            if ([DateTime]::UtcNow -ge $deadline) { throw "File in use: $exe. Stop any foreground agent." }
            Start-Sleep -Milliseconds 250
        }
    }
}

function Stop-AgentService {
    Stop-Service -Name $serviceName -ErrorAction Stop
    Wait-AgentExit
}

function New-AgentService {
    $options = @{
        Name = $serviceName
        DisplayName = $taskName
        PathName = $command
        ServiceType = [byte]16
        ErrorControl = [byte]1
        StartMode = 'Automatic'
        StartName = 'NT AUTHORITY\LocalService'
    }
    $result = Invoke-CimMethod -ClassName Win32_Service -MethodName Create -Arguments $options
    if ($result.ReturnValue -ne 0) { throw "Service creation failed ($($result.ReturnValue))" }
}

function Confirm-AgentDirectory {
    foreach ($path in @($directory, $exe, $config)) {
        if (!(Test-Path -LiteralPath $path)) { continue }
        $item = Get-Item -LiteralPath $path -Force
        if (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or
            ($item.PSIsContainer -ne ($path -eq $directory))) { throw "Unexpected path: $path" }
        $acl = Get-Acl -LiteralPath $path
        $sid = [Security.Principal.SecurityIdentifier]
        if ($acl.GetOwner($sid).Value -notin @('S-1-5-18','S-1-5-32-544',[Security.Principal.WindowsIdentity]::GetCurrent().User.Value)) {
            throw "Unexpected owner: $path"
        }
        foreach ($rule in $acl.GetAccessRules($true, $true, $sid)) {
            if ($rule.AccessControlType -ne 'Allow') { continue }
            $account = $rule.IdentityReference.Value
            if ($account -in @('S-1-5-18','S-1-5-32-544')) { continue }
            if ($account -eq 'S-1-5-19' -and !($rule.FileSystemRights -band [Security.AccessControl.FileSystemRights]'Write, Delete, ChangePermissions, TakeOwnership, DeleteSubdirectoriesAndFiles')) { continue }
            throw "Unexpected permissions: $path. Check the existing installation."
        }
    }
}

if ($PSScriptRoot -eq $directory) { throw 'Run from a separate extracted package directory.' }
Confirm-AgentDirectory
$service = Get-CimInstance -ClassName Win32_Service -Filter "Name='$serviceName'"
$task = Get-LegacyTask
if ($service -and $service.PathName -ne $command) { throw 'Service name already in use by another installation.' }
if ($task -and (@($task.Actions).Count -ne 1 -or $task.Actions[0].Execute -ne $exe -or
    $task.Actions[0].Arguments -ne ('-config "' + $config + '"'))) { throw 'Unrecognized scheduled task. No changes made.' }
if ($service -and $task) { throw 'Both service and task exist. Check for a duplicate installation.' }

if ($Action -eq 'Uninstall') {
    if ($service) {
        Stop-AgentService
        Invoke-ServiceControl delete $serviceName
        if ([Diagnostics.EventLog]::SourceExists($serviceName)) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
    }
    if ($task) {
        Stop-ScheduledTask -TaskName $taskName -TaskPath '\'
        Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false
    }
    Wait-AgentExit
    if (Test-Path -LiteralPath $exe) { Remove-Item -LiteralPath $exe }
    if ($RemoveConfig -and (Test-Path -LiteralPath $config)) { Remove-Item -LiteralPath $config }
    if (Test-Path -LiteralPath $config) { Write-Host "Kept $config" }
    if ((Test-Path -LiteralPath $directory) -and !(Get-ChildItem -LiteralPath $directory -Force)) {
        [IO.Directory]::Delete($directory, $false)
    }
    Write-Host 'PulseHub Agent uninstalled.'
    return
}

if ($Action -eq 'Update' -and !$service -and !$task) { throw 'No installed service or legacy task. Use Install-Agent.ps1.' }
if (!(Test-Path -LiteralPath $source -PathType Leaf)) { throw "Missing $binary in package." }
$credential = $config
if (!(Test-Path -LiteralPath $config)) {
    if ($service -or $task) { throw "Missing installed configuration: $config" }
    $credential = Join-Path $PSScriptRoot 'agent.json'
}
if (!(Test-Path -LiteralPath $credential -PathType Leaf)) { throw 'Put agent.json next to Install-Agent.ps1.' }
& $source -config $credential -check
if ($LASTEXITCODE -ne 0) { throw 'Invalid agent configuration. No changes made.' }

if (!(Test-Path -LiteralPath $directory)) {
    New-Item -ItemType Directory -Path $directory | Out-Null
    icacls.exe $directory /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-19:(OI)(CI)RX' | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Could not secure the installation directory.' }
    Confirm-AgentDirectory
}
if ($credential -ne $config) { [IO.File]::Copy($credential, $config, $false) }

$staged = Join-Path $directory ([IO.Path]::GetRandomFileName())
$backup = Join-Path $directory ([IO.Path]::GetRandomFileName())
$wasRunning = $service.State -eq 'Running'
$taskRunning = $task.State -eq 'Running'
$taskEnabled = $task -and $task.State -ne 'Disabled'
$created = $false
$eventCreated = $false
$swapped = $false
try {
    [IO.File]::Copy($source, $staged, $false)
    if ($taskEnabled) {
        Disable-ScheduledTask -TaskName $taskName -TaskPath '\' | Out-Null
        Stop-ScheduledTask -TaskName $taskName -TaskPath '\'
    }
    if ($service) { Stop-AgentService }
    Wait-AgentExit
    if (Test-Path -LiteralPath $exe) {
        [IO.File]::Replace($staged, $exe, $backup)
    } else {
        [IO.File]::Move($staged, $exe)
    }
    $swapped = $true
    if (!$service) {
        New-AgentService
        $created = $true
        Invoke-ServiceControl failure $serviceName reset= 86400 actions= restart/60000/restart/60000/restart/60000
        if (![Diagnostics.EventLog]::SourceExists($serviceName)) {
            [Diagnostics.EventLog]::CreateEventSource($serviceName, 'Application')
            $eventCreated = $true
        }
    }
    Start-Service -Name $serviceName
    if ((Get-Service -Name $serviceName).Status -ne 'Running') { throw 'Service did not reach Running.' }
    if ($task) { Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false }
} catch {
    $failure = $_
    if ($swapped) {
        if ($created -or $service) { Stop-AgentService }
        if ($created) { Invoke-ServiceControl delete $serviceName }
        if (Test-Path -LiteralPath $backup) { [IO.File]::Replace($backup, $exe, $staged) }
        else { Remove-Item -LiteralPath $exe }
    }
    if ($wasRunning) { Start-Service -Name $serviceName }
    if ($taskEnabled) {
        Enable-ScheduledTask -TaskName $taskName -TaskPath '\' | Out-Null
        if ($taskRunning) { Start-ScheduledTask -TaskName $taskName -TaskPath '\' }
    }
    if ($eventCreated) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
    throw $failure
} finally {
    if (Test-Path -LiteralPath $staged) { Remove-Item -LiteralPath $staged }
}
if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup }
Write-Host "PulseHubAgent running. Configuration: $config"
Write-Host 'Check the latest heartbeat in your Hub. Service logs: Event Viewer > Windows Logs > Application > PulseHubAgent.'
