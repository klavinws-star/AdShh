@echo off
setlocal
cd /d "%~dp0.."
where go >nul 2>nul || (echo Go is required. & exit /b 1)
go test ./... || exit /b 1
set GOOS=windows
set CGO_ENABLED=0
if not "%~1"=="" set GOARCH=%~1
if "%GOARCH%"=="" set GOARCH=amd64
if not "%GOARCH%"=="amd64" if not "%GOARCH%"=="arm64" if not "%GOARCH%"=="386" exit /b 2
go build -trimpath -ldflags "-s -w -H windowsgui" -o AdShh.exe ./cmd/adshh || exit /b 1
echo Built AdShh.exe for %GOARCH%
