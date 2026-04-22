@echo off
setlocal

set SCRIPT_DIR=%~dp0
set BINARY=%SCRIPT_DIR%openai-proxy.exe

if not exist "%BINARY%" (
    echo Error: openai-proxy.exe not found. Run build.bat first.
    exit /b 1
)

echo Starting openai-proxy...
start "openai-proxy" cmd /k "%BINARY%"
echo openai-proxy started in a new window.
endlocal
