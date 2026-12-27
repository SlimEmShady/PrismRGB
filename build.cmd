@echo off
setlocal
cd /d "%~dp0"
where makensis >nul 2>nul || set "PATH=%PATH%;%ProgramFiles(x86)%\NSIS;%ProgramFiles%\NSIS"
where makensis >nul 2>nul || (echo NSIS 3 requis & exit /b 1)
call npm ci || exit /b 1
call npm run build || exit /b 1
if not exist out mkdir out
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go mod verify || exit /b 1
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o out\PrismRGB.exe . || exit /b 1
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o out\PrismRGB-UI.exe ./desktop || exit /b 1
makensis -V2 -INPUTCHARSET UTF8 installer\setup.nsi || exit /b 1
powershell.exe -NoProfile -Command "Get-FileHash out\PrismRGB-Setup-1.0.0-x64.exe -Algorithm SHA256"
