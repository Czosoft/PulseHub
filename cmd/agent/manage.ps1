# Embedded in agent.exe. Paths are data, never interpolated into commands.
$ErrorActionPreference = 'Stop'
$action = $env:PULSEHUB_ACTION
$exe = $env:PULSEHUB_EXE
$directory = [IO.Path]::GetDirectoryName($exe)
$config = Join-Path $directory 'agent.json'
$command = '"' + $exe + '" -service -config "' + $config + '"'
$serviceName = 'PulseHubAgent'
$taskName = 'PulseHub Agent'
$legacy = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) 'PulseHub'
$oldExe = Join-Path $legacy 'pulse-agent-windows-amd64.exe'
$oldConfig = Join-Path $legacy 'agent.json'
$oldArgs = '-config "' + $oldConfig + '"'
$oldCommand = '"' + $oldExe + '" -service ' + $oldArgs
$system = [Environment]::SystemDirectory

function Set-AgentCommand([string]$Path) {
    $result = Invoke-CimMethod -InputObject $service -MethodName Change -Arguments @{PathName=$Path}
    if ($result.ReturnValue) { throw "Cannot update service path ($($result.ReturnValue))" }
}
function Invoke-AgentSC {
    & (Join-Path $system 'sc.exe') @args
    if ($LASTEXITCODE) { throw "Service operation failed ($LASTEXITCODE)" }
}
function Start-AgentService {
    Start-Service -Name $serviceName
    if ((Get-Service -Name $serviceName).Status -ne 'Running') { throw 'Service did not start.' }
}
function Confirm-Config {
    & $exe -config $config -check
    if ($LASTEXITCODE) { throw "Check $config before starting the service." }
}
function Protect-AgentFiles {
    # Only change the two agent files. Leave the chosen directory and its other files alone.
    foreach ($path in @($exe, $config)) {
        $item = Get-Item -LiteralPath $path -Force
        if ($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $item.LinkType) {
            throw "Use regular files, not links: $path"
        }
        $acl = Get-Acl -LiteralPath $path
        $acl.SetAccessRuleProtection($true, $false)
        foreach ($rule in $acl.GetAccessRules($true,$false,[Security.Principal.SecurityIdentifier])) {
            $acl.RemoveAccessRuleSpecific($rule)
        }
        foreach ($sid in @('S-1-5-18','S-1-5-32-544','S-1-5-19')) {
            $rights = if ($sid -eq 'S-1-5-19') { 'ReadAndExecute' } else { 'FullControl' }
            $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new([Security.Principal.SecurityIdentifier]::new($sid),$rights,'Allow'))
        }
        Set-Acl -LiteralPath $path -AclObject $acl
    }
}

$service = Get-CimInstance -ClassName Win32_Service -Filter "Name='$serviceName'"
if ($action -eq 'status') {
    if ($service) { Write-Host "$($service.State)  $($service.PathName)" }
    else { Write-Host 'PulseHubAgent is not installed.' }
    return
}
if (!([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Open a terminal as Administrator.'
}
if ($action -in @('start','stop','restart','uninstall')) {
    if (!$service -or $service.PathName -ne $command) { throw 'No service registered here. Run agent.exe status to find its path.' }
    if ($action -in @('start','restart')) {
        Confirm-Config
        Protect-AgentFiles
    }
    if ($action -ne 'start' -and $service.State -ne 'Stopped') { Stop-Service -Name $serviceName }
    if ($action -eq 'uninstall') {
        Invoke-AgentSC delete $serviceName
        if ([Diagnostics.EventLog]::SourceExists($serviceName)) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
        Write-Host "Service removed. Kept $exe and $config"
    } elseif ($action -ne 'stop') { Start-AgentService }
    return
}

$task = Get-ScheduledTask -TaskPath '\' | Where-Object { $_.TaskName -eq $taskName }
if ($action -eq 'install') {
    if ($service -or $task) { throw 'Already installed. Use status or migrate from the old ProgramData installation.' }
} elseif ($action -eq 'migrate') {
    if ((!$task -and !$service) -or ($task -and $service)) { throw 'Expected exactly one legacy task or service.' }
    if ($service -and ($service.PathName -ne $oldCommand -or $service.StartName -ne 'NT AUTHORITY\LocalService')) {
        throw 'This is not the original ProgramData service. Check agent.exe status.'
    }
    if ($task -and (@($task.Actions).Count -ne 1 -or $task.Actions[0].Execute -ne $oldExe -or $task.Actions[0].Arguments -ne $oldArgs)) {
        throw 'Unrecognized scheduled task. No changes made.'
    }
    if (!(Test-Path -LiteralPath $oldConfig -PathType Leaf)) { throw "Missing $oldConfig" }
    if (!(Test-Path -LiteralPath $config)) {
        # Create the destination with restricted permissions before writing credentials.
        $acl = [Security.AccessControl.FileSecurity]::new()
        $acl.SetAccessRuleProtection($true, $false)
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new([Security.Principal.SecurityIdentifier]::new('S-1-5-32-544'),'FullControl','Allow'))
        $stream = [IO.FileStream]::new($config, [IO.FileMode]::CreateNew, [Security.AccessControl.FileSystemRights]::Write, [IO.FileShare]::None, 4096, [IO.FileOptions]::None, $acl)
        try {
            $data = [IO.File]::ReadAllBytes($oldConfig)
            $stream.Write($data, 0, $data.Length)
        } finally { $stream.Dispose() }
    } elseif ((Get-FileHash -LiteralPath $config).Hash -ne (Get-FileHash -LiteralPath $oldConfig).Hash) {
        throw "Destination agent.json differs from the old configuration. Use a separate agent directory."
    }
} else { throw 'Unknown action.' }

Confirm-Config
Protect-AgentFiles
$wasRunning = $service.State -eq 'Running'
$taskRunning = $task.State -eq 'Running'
$taskEnabled = $task -and $task.State -ne 'Disabled'
$created = $false
$redirected = $false
$eventCreated = $false
try {
    if ($taskEnabled) {
        Disable-ScheduledTask -TaskName $taskName -TaskPath '\' | Out-Null
        Stop-ScheduledTask -TaskName $taskName -TaskPath '\'
        $deadline = [DateTime]::UtcNow.AddSeconds(20)
        while (Get-CimInstance Win32_Process -Filter "Name='pulse-agent-windows-amd64.exe'" | Where-Object { $_.ExecutablePath -eq $oldExe }) {
            if ([DateTime]::UtcNow -ge $deadline) { throw 'Old agent still running.' }
            Start-Sleep -Milliseconds 250
        }
    }
    if ($service) {
        if ($wasRunning) { Stop-Service -Name $serviceName }
        Set-AgentCommand $command
        $redirected = $true
    } else {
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
        if ($result.ReturnValue) { throw "Cannot create service ($($result.ReturnValue))" }
        $created = $true
        Invoke-AgentSC failure $serviceName reset= 86400 actions= restart/60000/restart/60000/restart/60000
    }
    if (![Diagnostics.EventLog]::SourceExists($serviceName)) {
        [Diagnostics.EventLog]::CreateEventSource($serviceName, 'Application')
        $eventCreated = $true
    }
    Start-AgentService
    if ($task) { Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false }
} catch {
    $failure = $_
    if ($created -or $redirected) {
        if ((Get-Service -Name $serviceName).Status -ne 'Stopped') { Stop-Service -Name $serviceName }
        if ($created) { Invoke-AgentSC delete $serviceName }
        if ($redirected) { Set-AgentCommand $oldCommand }
    }
    if ($wasRunning) { Start-Service -Name $serviceName }
    if ($taskEnabled) {
        Enable-ScheduledTask -TaskName $taskName -TaskPath '\' | Out-Null
        if ($taskRunning) { Start-ScheduledTask -TaskName $taskName -TaskPath '\' }
    }
    if ($eventCreated) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
    throw $failure
}
Write-Host "PulseHubAgent running. Configuration: $config"
