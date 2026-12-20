@echo off
chcp 936 >nul 2>nul
setlocal
cd /d "%~dp0"

rem ===== FS OJ 公共启动逻辑：接受一个参数 client / native / mock / gojudge =====
set MODE=%~1
if "%MODE%"=="" set MODE=client

if not defined OJ_ADDR set OJ_ADDR=127.0.0.1:8080
set OJ_DB=data\oj.db
set OJ_UPLOAD_DIR=data\uploads
set OJ_WEB_DIR=web\dist
set OJ_JUDGE_MODE=%MODE%
set OJ_WORKERS=2
rem 编译器不在 PATH 里时，把下面这行的 rem 去掉并改成完整路径：
rem set OJ_CPP_COMPILER=D:\mingw64\bin\g++.exe
if "%MODE%"=="gojudge" (
  if "%OJ_GOJUDGE_URL%"=="" set OJ_GOJUDGE_URL=http://127.0.0.1:5050
)

title FS OJ (%MODE%)
cls
echo ============================================================
echo    FS OJ - 本地判题平台
echo    判题模式: %MODE%
echo    目录: %cd%
echo ============================================================
echo.

if not exist "server\oj-backend.exe" goto no_exe
if not exist "web\dist\index.html" goto no_web

netstat -ano | findstr /c:":8080 " | findstr /i "LISTENING" >nul 2>nul
if not errorlevel 1 goto port_busy

if /i not "%MODE%"=="native" goto cc_ok
rem 包内 toolchain（双击「安装编译器.cmd」会装到这里），有就直接用
if not defined OJ_CPP_COMPILER if exist "toolchain\w64devkit\bin\g++.exe" set "OJ_CPP_COMPILER=%cd%\toolchain\w64devkit\bin\g++.exe"
if not defined OJ_CPP_COMPILER if exist "toolchain\bin\g++.exe" set "OJ_CPP_COMPILER=%cd%\toolchain\bin\g++.exe"
set "CC=%OJ_CPP_COMPILER%"
if not defined CC set "CC=g++"
if "%CC:~1,1%"==":" goto cc_file
where %CC% >nul 2>nul
if not errorlevel 1 goto cc_ok
goto cc_missing
:cc_file
if exist "%CC%" goto cc_ok
:cc_missing
echo [提示] 没找到编译器 %CC%，真判题会全部编译失败（页面本身还能正常用）。
echo        只想先看界面：关掉这个窗口，改双击 start-oj-mock.cmd
echo        推荐：双击同目录下的「安装编译器.cmd」，自动下载 w64devkit 到 toolchain（约 90MB，只需一次）
echo        或：装 MinGW-w64 后把 bin 加进 PATH，或在这里的 set OJ_CPP_COMPILER= 写死 g++.exe 路径
echo.
:cc_ok

if not exist "data" mkdir "data"

set "OJ_CPP_COMPILER=%CC%"

echo 正在启动服务，2 秒后自动打开浏览器 ...
echo 页面地址  http://127.0.0.1:8080
echo 关闭这个窗口 或 双击 stop-oj.cmd  就是停止服务
echo.
echo ---------- 下面是后端日志，出错时把这里的内容截图发给我 ----------
echo.

start "" /min powershell -NoProfile -WindowStyle Hidden -Command "Start-Sleep -Seconds 2; Start-Process 'http://127.0.0.1:8080'" >nul 2>nul

"server\oj-backend.exe"

echo.
echo ---------- 服务已退出 ----------
echo 如果是意外退出，上面应该有报错信息，截图发我。
pause
exit /b 0

:no_exe
echo [错误] 找不到 server\oj-backend.exe
echo        解压时可能漏文件，或被杀毒软件删了。请重新解压整个 FS-OJ 文件夹。
echo        当前目录: %cd%
echo.
pause
exit /b 1

:no_web
echo [错误] 找不到 web\dist\index.html（前端文件不全）
echo        请重新解压整个 FS-OJ 文件夹，不要把 web 目录单独挪走。
echo        当前目录: %cd%
echo.
pause
exit /b 1

:port_busy
echo [错误] 8080 端口被别的程序占用了
netstat -ano | findstr /c:":8080 "
echo.
echo        先双击 stop-oj.cmd 试试；还不行就关掉占用 8080 的程序，
echo        或者用记事本把本文件里的 OJ_ADDR 改成 127.0.0.1:8090。
echo.
pause
exit /b 1
