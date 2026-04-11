@echo off
setlocal

set "SCRIPT_DIR=%~dp0"
REM Remove trailing backslash
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"

REM Check if already in PATH
echo %PATH% | findstr /i /c:"%SCRIPT_DIR%\cli" >nul 2>&1
if %errorlevel%==0 (
    echo claudebox is already in your PATH.
) else (
    REM Add to user PATH permanently
    for /f "tokens=2*" %%A in ('reg query "HKCU\Environment" /v Path 2^>nul') do set "USER_PATH=%%B"
    if defined USER_PATH (
        setx Path "%USER_PATH%;%SCRIPT_DIR%\cli" >nul
    ) else (
        setx Path "%SCRIPT_DIR%\cli" >nul
    )
    echo Added claudebox to your PATH.
)

REM Check for existing Claude config
if exist "%USERPROFILE%\.claude" (
    echo Found existing ~/.claude config — claudebox will use your local auth.
) else (
    echo No ~/.claude found — Claude will ask you to login on first run.
)

REM Build the Docker image
echo.
echo Building claudebox Docker image...
docker build -t claudebox "%SCRIPT_DIR%\docker"

echo.
echo Done! Restart your terminal, then run: claudebox
