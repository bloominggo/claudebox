@echo off
REM claudebox: Launch Claude Code CLI in a sandboxed Docker container
REM Usage: claudebox [--local-auth | --container-auth] [project-dir]

set "SCRIPT_DIR=%~dp0"
set "COMPOSE_FILE=%SCRIPT_DIR%..\docker\docker-compose.yml"
set "AUTH_MODE="
set "PROJECT_DIR="

REM Parse args
:parse
if "%~1"=="" goto :done_parse
if "%~1"=="--local-auth"     ( set "AUTH_MODE=local"     & shift & goto :parse )
if "%~1"=="--container-auth" ( set "AUTH_MODE=container"  & shift & goto :parse )
set "PROJECT_DIR=%~1"
shift
goto :parse
:done_parse

if "%PROJECT_DIR%"=="" set "PROJECT_DIR=%CD%"

REM Prompt if no flag given
if not "%AUTH_MODE%"=="" goto :run
echo How do you want to authenticate Claude?
echo   1) Use local ~/.claude config (reuse host auth)
echo   2) Login inside the container (persists via Docker volume)
set /p "choice=Choose [1/2]: "
if "%choice%"=="1" ( set "AUTH_MODE=local" ) else if "%choice%"=="2" ( set "AUTH_MODE=container" ) else ( echo Invalid choice. & exit /b 1 )

:run
if "%AUTH_MODE%"=="local" (
    set "CLAUDE_CONFIG=%USERPROFILE%\.claude"
    if not exist "%USERPROFILE%\.claude" (
        echo No ~/.claude found. Claude will ask you to login on first run.
        mkdir "%USERPROFILE%\.claude"
    )
    docker compose -f "%COMPOSE_FILE%" --profile local run --rm claudebox
) else (
    docker compose -f "%COMPOSE_FILE%" --profile container run --rm claudebox-container
)
