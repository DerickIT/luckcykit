@echo off
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-luckytv-test-windows.ps1" %*
set EXITCODE=%ERRORLEVEL%
if not "%EXITCODE%"=="0" (
  echo.
  echo LuckyTV Windows 构建失败（退出码 %EXITCODE%）。
  pause
)
exit /b %EXITCODE%
