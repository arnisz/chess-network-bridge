# setup.bat - Alternative Setup-Script
@echo off
echo Setting up Chess Network Bridge project...

REM Erstelle Ordnerstruktur
mkdir config
mkdir logger
mkdir uci
mkdir game
mkdir network

echo Project structure created!
echo.
echo Please copy the individual files into their respective folders:
echo - main.go in root folder
echo - config/config.go
echo - logger/logger.go
echo - uci/engine.go
echo - game/state.go
echo - network/protocol.go, master.go, slave.go
echo - config.yaml in root folder
echo.
echo Then run: build.bat
pause