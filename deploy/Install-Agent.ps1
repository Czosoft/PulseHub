#Requires -RunAsAdministrator
param()
$ErrorActionPreference = 'Stop'
& (Join-Path $PSScriptRoot 'Agent-Service.ps1') -Action Install
