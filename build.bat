# build.bat
@echo off
echo Initializing Go module...
go mod init chess-network-bridge
go mod tidy
echo.
echo Building Chess Network Bridge...
go build -ldflags="-s -w" -o chess-network-bridge.exe .
if %ERRORLEVEL% == 0 (
    echo Build successful: chess-network-bridge.exe
) else (
    echo Build failed!
    exit /b 1
)
pause