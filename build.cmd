@echo off
rem Builds SpeedEditorLR2.exe. Requires Go 1.24+ (https://go.dev/dl/).
rem Downloads the Go modules on first build (or uses vendor\ if present).
cd /d "%~dp0"
where go >nul 2>nul || (echo Go not found. Install it from https://go.dev/dl/ & pause & exit /b 1)
go build -trimpath -ldflags "-s -w -H=windowsgui" -o SpeedEditorLR2.exe .
if errorlevel 1 (echo Build failed. & pause & exit /b 1)
echo Done: %~dp0SpeedEditorLR2.exe
echo Is the app already running? Rename the file to SpeedEditorLR2.update.exe and put it next to the running exe: it swaps itself within seconds.
pause
