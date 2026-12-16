@echo off
setlocal
cd /d "%~dp0" || exit /b 1
if not exist ".\agent.json" (
  echo Put agent.json next to agent.exe first.
  if /I not "%~1"=="-quiet" pause
  exit /b 1
)
".\agent.exe" install
set "result=%errorlevel%"
if /I not "%~1"=="-quiet" pause
exit /b %result%
