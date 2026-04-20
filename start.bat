@echo off
chcp 65001 >nul 2>&1
title YashanRest Demo

echo ============================================
echo   YashanRest - Power Bank Sales Demo
echo ============================================
echo.

echo [1/5] Checking .env...
if not exist .env (
    if exist .env.example (
        copy .env.example .env >nul
        echo   Created .env from .env.example
    ) else (
        echo   WARNING: No .env file found
    )
) else (
    echo   .env found
)

echo.
echo [2/5] Checking YashanDB Docker container...
docker ps --filter "name=yashandb" --format "{{.Names}}" 2>nul | findstr /x "yashandb" >nul 2>&1
if %errorlevel%==0 (
    echo   YashanDB container is running
) else (
    docker ps -a --filter "name=yashandb" --format "{{.Names}}" 2>nul | findstr /x "yashandb" >nul 2>&1
    if %errorlevel%==0 (
        echo   Starting existing YashanDB container...
        docker start yashandb >nul 2>&1
    ) else (
        echo   Creating YashanDB container...
        echo   Please ensure the YashanDB Docker image is available.
        echo   Run: docker load -i docs\yashandb-image-*.tar.gz
        docker run -d --name yashandb -p 1688:1688 yashandb:yashandb-image-23.4.1.109-linux-x86_64 >nul 2>&1
        if %errorlevel% neq 0 (
            echo   WARNING: Could not start YashanDB container.
            echo   Please start YashanDB manually and re-run this script.
        )
    )
    echo   Waiting 30 seconds for database to start...
    timeout /t 30 /nobreak >nul
)

echo.
echo [3/5] Waiting for database connection...
set PATH=%PATH%;C:\Program Files\Go\bin
:retry
go run ./cmd/initdb/ --check-only >nul 2>&1
if %errorlevel% neq 0 (
    timeout /t 5 /nobreak >nul
    goto retry
)
echo   Database is ready

echo.
echo [4/5] Initializing demo data...
go run ./cmd/initdb/
if %errorlevel% neq 0 (
    echo   WARNING: Demo data initialization failed (tables may already exist)
)

echo.
echo [5/5] Starting YashanRest API server...
echo.
echo   API:       http://localhost:8080/api/customers
echo   Console:   http://localhost:8080/console
echo   Docs:      http://localhost:8080/api/docs
echo   Health:    http://localhost:8080/health
echo.
echo   Press Ctrl+C to stop
echo.

go run ./cmd/yashanrest/
