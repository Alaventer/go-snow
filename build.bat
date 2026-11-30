@echo off
setlocal
cd /d "%~dp0"

where go >nul 2>&1
if errorlevel 1 (
  echo Go not found. Install it from https://go.dev/dl and reopen the console.
  goto :fail
)

go build -ldflags="-s -w -H windowsgui" -o snow.exe .
if errorlevel 1 goto :fail

echo.
echo Done: %~dp0snow.exe
pause
exit /b 0

:fail
echo.
echo Build failed, see the error above.
pause
exit /b 1
