@echo off
setlocal
cd /d "%~dp0"
where npm.cmd >nul 2>&1
if errorlevel 1 (
    echo Node.js / npm was not found. Please install Node.js first.
    pause
    exit /b 1
)
echo Starting frontend and Go backend...
echo Frontend: http://127.0.0.1:5173/
echo Backend:  http://127.0.0.1:8080/
echo Press Ctrl+C to stop both services.
call npm.cmd run dev
set "POKE_EXIT_CODE=%ERRORLEVEL%"
if not "%POKE_EXIT_CODE%"=="0" (
    echo Startup failed. Check the errors above.
    pause
)
exit /b %POKE_EXIT_CODE%
