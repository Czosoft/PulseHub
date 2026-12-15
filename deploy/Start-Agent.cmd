@echo off
setlocal
cd /d "%~dp0"
if not exist ".\agent.json" (
  echo Missing agent.json. Download it from PulseHub for THIS server.
  echo Put agent.json next to Start-Agent.cmd.
  if /I not "%~1"=="-once" pause
  exit /b 1
)
echo Starting Windows agent. Press Ctrl+C to stop.
set "once="
if /I "%~1"=="-once" set "once=-once"
".\pulse-agent-windows-amd64.exe" -config ".\agent.json" %once%
if errorlevel 1 (
  if /I not "%~1"=="-once" pause
  exit /b 1
)
exit /b 0
