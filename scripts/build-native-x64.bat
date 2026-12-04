@echo off
setlocal
cd /d "%~dp0.."
rem Run in an x64 Native Tools Command Prompt for Visual Studio 2022.
rem Requires MSVC, Windows SDK (C++/WinRT headers), and Go.
where cl >nul 2>nul || (echo Use the x64 Native Tools Command Prompt for VS. & exit /b 1)
where go >nul 2>nul || (echo Go required. & exit /b 1)
if /i not "%VSCMD_ARG_TGT_ARCH%"=="x64" (echo x64 toolchain required. & exit /b 1)
cl /nologo /std:c++17 /EHsc /O2 /MT /utf-8 /DNOMINMAX cmd\adshh\nativecover\main.cpp /Fe:cmd\adshh\nativecover\AdShhCover.exe /Fo:cmd\adshh\nativecover\cover.obj /link windowsapp.lib || exit /b 1
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go test ./... || exit /b 1
go build -tags nativecover -trimpath -ldflags "-s -w -H windowsgui" -o AdShh.exe ./cmd/adshh || exit /b 1
echo Built native-cover x64 edition.
