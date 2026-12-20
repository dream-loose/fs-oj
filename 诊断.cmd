@echo off
chcp 936 >nul 2>nul
cd /d "%~dp0"
set LOG=%cd%\diagnose.txt
if exist "%LOG%" del "%LOG%"

echo.
echo   FS OJ 诊断：会临时启动一次后端、请求一次接口，然后把结果存成 diagnose.txt
echo   期间如果本来就有服务在跑，最后会被一起关掉，诊断完重新双击 start-oj.cmd 就行。
echo.
echo   正在检查，大约 10 秒 ...
echo.

(
echo ============================================================
echo  FS OJ 环境诊断
echo  时间: %date% %time%
echo  目录: %cd%
echo ============================================================
echo.
echo [1] 系统与代码页
ver
chcp
echo.
echo [2] 关键文件
if exist "server\oj-backend.exe" (echo    server\oj-backend.exe    OK) else (echo    server\oj-backend.exe    缺失 !!!)
if exist "web\dist\index.html" (echo    web\dist\index.html      OK) else (echo    web\dist\index.html      缺失 !!!)
if exist "web\dist\assets" (echo    web\dist\assets          OK) else (echo    web\dist\assets          缺失 !!!)
echo.
echo [3] 本目录内容
dir /b
echo.
echo [4] 端口占用情况（有输出说明被占用）
netstat -ano | findstr ":8080"
netstat -ano | findstr ":5173"
echo.
echo [5] 编译器 / 运行时
where g++
if not errorlevel 1 g++ -dumpversion
where node
where powershell
echo.
echo [6] 启动后端 + 请求 /api/v1/health
) >> "%LOG%" 2>&1

start "FS OJ diag" /min /d "%~dp0" "server\oj-backend.exe"
timeout /t 3 /nobreak >nul

(
powershell -NoProfile -Command "try { $r = Invoke-WebRequest -UseBasicParsing -TimeoutSec 5 'http://127.0.0.1:8080/api/v1/health'; 'HTTP ' + $r.StatusCode + '  ' + $r.Content } catch { '请求失败: ' + $_.Exception.Message }"
echo.
echo [7] 首页能不能拿到（应含 ^<!doctype html^>）
powershell -NoProfile -Command "try { $r = Invoke-WebRequest -UseBasicParsing -TimeoutSec 5 'http://127.0.0.1:8080/'; 'HTTP ' + $r.StatusCode + '  长度 ' + $r.Content.Length } catch { '请求失败: ' + $_.Exception.Message }"
) >> "%LOG%" 2>&1

taskkill /f /im oj-backend.exe >nul 2>nul

(
echo.
echo [8] 诊断结束。把 diagnose.txt 发给我即可。
) >> "%LOG%" 2>&1

cls
type "%LOG%"
echo.
echo ============================================================
echo  以上内容已保存到:  %LOG%
echo  把这个文件发给我，我就能定位问题。
echo ============================================================
pause
