@echo off
setlocal

echo Building openai-proxy...

where go >nul 2>nul
if %errorlevel% neq 0 (
    echo Error: Go is not installed or not in PATH
    exit /b 1
)

cd /d "%~dp0"

go build -o openai-proxy.exe .\cmd\

if %errorlevel% neq 0 (
    echo Build failed
    exit /b 1
)

echo Build successful: %~dp0openai-proxy.exe
endlocal
