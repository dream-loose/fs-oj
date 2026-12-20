@echo off
chcp 65001 >nul
cd /d "%~dp0"
if not exist data mkdir data
if "%OJ_JWT_SECRET%"=="" set OJ_JWT_SECRET=local-oj-dev-secret-change-me
echo 启动 FS OJ 后端 http://127.0.0.1:8080  接口前缀 /api/v1
echo 演示账号 admin/admin123 、 demo/123456   关闭本窗口即停止服务
echo.
if exist bin\oj-backend.exe (
  bin\oj-backend.exe
) else (
  go run .
)
pause
