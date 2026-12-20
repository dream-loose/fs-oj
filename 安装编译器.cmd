@echo off
chcp 936 >nul 2>nul
setlocal enabledelayedexpansion
cd /d "%~dp0"

rem ===== FS OJ 真实判题：一键安装 C++ 编译器（w64devkit，便携版，不写注册表） =====
rem 需要联网下载一次（约 90MB）。装完在 toolchain 目录，删除整个文件夹即可卸载。

set URL=https://github.com/skeeto/w64devkit/releases/download/v2.12.1/w64devkit-x64-2.12.1.7z.exe
set DIR=%~dp0toolchain

title FS OJ - 安装编译器
cls
echo ============================================================
echo    FS OJ 真实判题 · 安装 C++ 编译器
echo ============================================================
echo.

if exist "%DIR%\w64devkit\bin\g++.exe" goto already
if exist "%DIR%\bin\g++.exe" goto already
where g++ >nul 2>nul
if not errorlevel 1 goto inpath

if not exist "%DIR%" mkdir "%DIR%"

echo 正在下载 w64devkit（约 90MB，请耐心等，别关窗口）...
echo 地址: %URL%
echo.
powershell -NoProfile -ExecutionPolicy Bypass -Command "$ProgressPreference='SilentlyContinue'; [Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12; Invoke-WebRequest -Uri '%URL%' -OutFile '%DIR%\_w64devkit.7z.exe'" 
if errorlevel 1 goto dlfail
if not exist "%DIR%\_w64devkit.7z.exe" goto dlfail

echo.
echo 正在解压到 toolchain\ ...
pushd "%DIR%"
"_w64devkit.7z.exe" -y >nul
set RC=!errorlevel!
popd
del /q "%DIR%\_w64devkit.7z.exe" >nul 2>nul

if exist "%DIR%\w64devkit\bin\g++.exe" goto done
if exist "%DIR%\bin\g++.exe" goto done

echo [失败] 解压后没找到 bin\g++.exe（返回值 !RC!）。
echo        可以把 toolchain 目录整个删掉，手动运行下载的 w64devkit 自解压包，
echo        把解压出的 w64devkit 文件夹放进 toolchain\ 下，再重试启动。
pause
exit /b 1

:already
echo [跳过] 已经有编译器了：
if exist "%DIR%\w64devkit\bin\g++.exe" echo        %DIR%\w64devkit\bin\g++.exe
if exist "%DIR%\bin\g++.exe" echo        %DIR%\bin\g++.exe
goto done

:inpath
echo [跳过] 系统 PATH 里已经有 g++，直接就能真判题。
for /f "delims=" %%i in ('where g++') do echo        %%i
goto done

:dlfail
echo.
echo [失败] 下载没成功（网络被拦或 GitHub 访问不了）。
echo        办法一：挂梯子/换网络后重新双击本文件；
echo        办法二：浏览器打开下面地址，下载后双击运行，把解压出的 w64devkit
echo                文件夹放到本目录的 toolchain\ 里：
echo        %URL%
echo        办法三：你机器上已装 MinGW-w64 / MSYS2 / Dev-C++，直接把 g++.exe 的完整路径
echo                写进 _run.cmd 的 set OJ_CPP_COMPILER= 那一行。
pause
exit /b 1

:done
echo.
echo 完成。以后直接双击 start-oj.cmd 就是真实判题（编译 + 跑测试点 + 比对输出）。
echo 想确认链路通不通：进后台 → 评测机 → 跑一次自检，能看到「编译 → 运行 → 比对」每一步。
echo.
pause
exit /b 0
