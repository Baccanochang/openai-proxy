@echo off
setlocal

taskkill /IM openai-proxy.exe /F 2>nul
if %errorlevel% equ 0 (
    echo openai-proxy stopped.
) else (
    echo openai-proxy is not running.
)

endlocal
