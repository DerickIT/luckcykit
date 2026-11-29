@echo off
rem 双击或在 cmd 中运行：启动 LuckyTV Wails 桌面调试客户端rem 额外参数会转给 scripts\dev-windows.ps1，例如：dev-desktop.cmd -Delve
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0..\scripts\dev-windows.ps1" -Desktop %*
set EXITCODE=%ERRORLEVEL%
if not "%EXITCODE%"=="0" (
  echo.
  echo 桌面调试启动失败（退出码 %EXITCODE%）。按任意键关闭窗口。
  pause >nul
)
exit /b %EXITCODE%
