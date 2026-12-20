@echo off
chcp 936 >nul
cd /d "%~dp0"
title FS OJ 判题沙箱（go-judge）

where docker >nul 2>nul
if errorlevel 1 (
  echo.
  echo   未检测到 Docker。
  echo   Windows 上请先装 Docker Desktop：https://www.docker.com/products/docker-desktop/
  echo   或者改用 WSL2 里的 native 判题（见 说明.txt 第五节）。
  echo.
  pause
  exit /b 1
)

echo [1/2] 构建并启动 go-judge ...
docker compose up -d --build
if errorlevel 1 (
  echo.
  echo   启动失败，看上面的报错。常见原因：Docker Desktop 没运行、端口 5050 被占用。
  echo.
  pause
  exit /b 1
)

echo [2/2] 等待沙箱就绪 ...
timeout /t 5 >nul
curl -s http://127.0.0.1:5050/version
echo.
echo.
echo   沙箱地址：http://127.0.0.1:5050
echo   启动后端时先设：set OJ_JUDGE_MODE=gojudge ^&^& set OJ_GOJUDGE_URL=http://127.0.0.1:5050
echo   或直接双击上一层的 start-oj-gojudge.cmd
echo.
pause
