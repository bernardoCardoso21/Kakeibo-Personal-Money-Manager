@echo off
title Kakeibo
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0install\start.ps1"
set "RESULT=%ERRORLEVEL%"
if not "%KAKEIBO_NO_BROWSER%"=="1" (
  echo.
  echo You can close this window.
  pause >nul
)
exit /b %RESULT%
