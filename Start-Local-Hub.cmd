@echo off
setlocal
cd /d "%~dp0"
echo Starting PulseHub in Ubuntu-24.04 ...
wsl.exe -d Ubuntu-24.04 -u root --exec docker inspect pulsehub-local-hub-1 >nul 2>nul
if errorlevel 1 goto setup
wsl.exe -d Ubuntu-24.04 -u root --exec docker start pulsehub-local-hub-1
if errorlevel 1 goto fail
goto ready
:setup
wsl.exe -d Ubuntu-24.04 -u root --exec env HUB_DOCKERFILE=Dockerfile.offline HUB_BIND=127.0.0.1 HUB_ADMIN_PORT=18086 HUB_REPORT_PORT=19443 docker compose -p pulsehub-local up --build -d
if errorlevel 1 goto fail
:ready
powershell.exe -NoProfile -Command "Start-Process -FilePath wsl.exe -WindowStyle Hidden -ArgumentList '-d Ubuntu-24.04 -u root --exec docker wait pulsehub-local-hub-1' -ErrorAction Stop; foreach ($attempt in 1..20) { try { $page = Invoke-WebRequest -UseBasicParsing -Uri 'http://127.0.0.1:18086/' -TimeoutSec 2; if ($page.Content.Contains('PulseHub')) { exit 0 } } catch { }; Start-Sleep -Milliseconds 500 }; exit 1"
if errorlevel 1 goto fail
echo Local dashboard  http://127.0.0.1:18086/
echo Local demo       http://127.0.0.1:18086/?demo=1
if /I "%~1"=="--check" exit /b 0
echo Copy this private management key to log in:
wsl.exe -d Ubuntu-24.04 -u root --exec docker exec pulsehub-local-hub-1 /hub token
start "" "http://127.0.0.1:18086/"
echo You can close this window after login.
pause
exit /b 0
:fail
echo Failed to start. Check Ubuntu-24.04, Docker, Compose and ports 18086 / 19443.
if /I not "%~1"=="--check" pause
exit /b 1
