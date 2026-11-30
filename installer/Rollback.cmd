@echo off
powershell.exe -NoProfile -File "%~dp0Install.ps1" -Rollback
if errorlevel 1 pause
