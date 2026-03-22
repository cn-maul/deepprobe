@echo off
REM Build script for DeepProbe (dxprobe) - Windows version
REM Builds binaries for all supported platforms

setlocal enabledelayedexpansion

set VERSION=0.1.0
for /f "tokens=2 delims==" %%i in ('wmic os get localdatetime /value') do set "dt=%%i"
set "BUILD_TIME=%dt:~0,4%-%dt:~4,2%-%dt:~6,2%_%dt:~8,2%:%dt:~10,2%:%dt:~12,2%"
set GIT_COMMIT=unknown
for /f "tokens=*" %%i in ('git rev-parse --short HEAD 2^>nul') do set "GIT_COMMIT=%%i"

set LDFLAGS=-X main.version=%VERSION% -X main.buildTime=%BUILD_TIME% -X main.gitCommit=%GIT_COMMIT%

echo Building dxprobe v%VERSION%...

if not exist "dist" mkdir dist

REM Windows
echo   - windows/amd64
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_windows_amd64.exe ./cmd/dxprobe

echo   - windows/arm64
set GOOS=windows
set GOARCH=arm64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_windows_arm64.exe ./cmd/dxprobe

REM Linux
echo   - linux/amd64
set GOOS=linux
set GOARCH=amd64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_linux_amd64 ./cmd/dxprobe

echo   - linux/arm64
set GOOS=linux
set GOARCH=arm64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_linux_arm64 ./cmd/dxprobe

REM macOS
echo   - darwin/amd64
set GOOS=darwin
set GOARCH=amd64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_darwin_amd64 ./cmd/dxprobe

echo   - darwin/arm64
set GOOS=darwin
set GOARCH=arm64
go build -ldflags "%LDFLAGS%" -o dist/dxprobe_darwin_arm64 ./cmd/dxprobe

echo Build complete! Binaries are in dist/ directory
dir dist

endlocal
