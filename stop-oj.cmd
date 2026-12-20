@echo off
chcp 936 >nul 2>nul
cd /d "%~dp0"
echo 正在停止 FS OJ 后端 ...
taskkill /f /im oj-backend.exe >nul 2>nul
if errorlevel 1 (
  echo 没有发现正在运行的 oj-backend.exe
) else (
  echo 已停止。
)
echo.
timeout /t 2 /nobreak >nul
