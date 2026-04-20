@echo off
chcp 65001 >nul 2>&1
echo Stopping YashanRest...

REM Kill any running yashanrest processes
taskkill /f /im yashanrest.exe >nul 2>&1

REM Stop the Docker container (but don't remove it)
docker stop yashandb >nul 2>&1

echo YashanRest stopped.
