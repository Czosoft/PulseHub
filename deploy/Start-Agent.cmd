@echo off
setlocal
cd /d "%~dp0" || exit /b 1
if not exist ".\agent.json" (
  echo Missing agent.json. Download it from PulseHub for THIS server.
  echo Put agent.json next to Start-Agent.cmd.
  if /I not "%~1"=="-once" pause
  exit /b 1
)
if /I "%~1"=="-once" (
  ".\agent.exe" -once
) else (
  ".\agent.exe" start
)
if errorlevel 1 (
  if /I not "%~1"=="-once" pause
  exit /b 1
)
exit /b 0
