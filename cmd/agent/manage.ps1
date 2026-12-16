# Embedded in agent.exe. Paths are data, never interpolated into commands.
$ErrorActionPreference = 'Stop'
$action = $env:PULSEHUB_ACTION
$exe = $env:PULSEHUB_EXE
$directory = [IO.Path]::GetDirectoryName($exe)
$config = Join-Path $directory 'agent.json'
$command = '"' + $exe + '" -service -config "' + $config + '"'
$serviceName = 'PulseHubAgent'
$system = [Environment]::SystemDirectory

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
    # LocalService needs to enter the working directory even under a private profile.
    # This rule does not propagate to sibling files or subdirectories.
    $directoryAcl = Get-Acl -LiteralPath $directory
    $localService = [Security.Principal.SecurityIdentifier]::new('S-1-5-19')
    $directoryAcl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($localService,'Traverse, ReadAttributes, Synchronize','Allow'))
    Set-Acl -LiteralPath $directory -AclObject $directoryAcl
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
if (!([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Open a terminal as Administrator.'
}
if ($action -eq 'uninstall') {
    if (!$service -or $service.PathName -ne $command) { throw 'No PulseHubAgent service registered in this directory.' }
    if ($service.State -ne 'Stopped') { Stop-Service -Name $serviceName }
    Invoke-AgentSC delete $serviceName
    if ([Diagnostics.EventLog]::SourceExists($serviceName)) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
    Write-Host "Service removed. Kept $exe and $config"
    return
}
if ($action -ne 'install') { throw 'Unknown action.' }
if ($service) { throw "PulseHubAgent is already installed. $($service.PathName)" }

Confirm-Config
Protect-AgentFiles
$options = @{
    Name = $serviceName
    DisplayName = 'PulseHub Agent'
    PathName = $command
    ServiceType = [byte]16
    ErrorControl = [byte]1
    StartMode = 'Automatic'
    StartName = 'NT AUTHORITY\LocalService'
}
$result = Invoke-CimMethod -ClassName Win32_Service -MethodName Create -Arguments $options
if ($result.ReturnValue) { throw "Cannot create service ($($result.ReturnValue))" }
$eventCreated = $false
try {
    Invoke-AgentSC failure $serviceName reset= 86400 actions= restart/60000/restart/60000/restart/60000
    if (![Diagnostics.EventLog]::SourceExists($serviceName)) {
        [Diagnostics.EventLog]::CreateEventSource($serviceName, 'Application')
        $eventCreated = $true
    }
    Start-AgentService
} catch {
    $failure = $_
    if ((Get-Service -Name $serviceName).Status -ne 'Stopped') { Stop-Service -Name $serviceName }
    Invoke-AgentSC delete $serviceName
    if ($eventCreated) { [Diagnostics.EventLog]::DeleteEventSource($serviceName) }
    throw $failure
}
Write-Host "PulseHubAgent running. Configuration: $config"
