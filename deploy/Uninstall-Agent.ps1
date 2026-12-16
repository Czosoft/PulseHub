#Requires -RunAsAdministrator
param([switch]$RemoveConfig)
$ErrorActionPreference = 'Stop'
& (Join-Path $PSScriptRoot 'Agent-Service.ps1') -Action Uninstall -RemoveConfig:$RemoveConfig
