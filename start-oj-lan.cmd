@echo off
chcp 936 >nul 2>nul
setlocal enabledelayedexpansion
rem 局域网模式：监听 0.0.0.0，同学用下面列出的地址打开网页，判题节点也填这个地址
set "OJ_ADDR=0.0.0.0:8080"
echo 本机局域网地址（同学浏览器打开、判题节点 -server 都填它）:
for /f "tokens=2 delims=:" %%a in ('ipconfig ^| findstr /c:"IPv4"') do (
  set "IP=%%a"
  set "IP=!IP: =!"
  echo     http://!IP!:8080
)
echo.
call "%~dp0_run.cmd" client