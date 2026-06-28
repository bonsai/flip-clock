@echo off
REM Flip-Flap Clock Wrapper Launcher
REM Usage: wrapper-launch.bat [X] [Y] [WIDTH] [HEIGHT]

set X=%1
set Y=%2
set WIDTH=%3
set HEIGHT=%4

if "%X%"=="" set X=100
if "%Y%"=="" set Y=100
if "%WIDTH%"=="" set WIDTH=80
if "%HEIGHT%"=="" set HEIGHT=24

REM Move and resize console window using PowerShell
powershell -Command "$Host.UI.RawUI.WindowTitle = 'Flip-Flap Clock Wrapper'; $Host.UI.RawUI.CursorPosition = New-Object System.Management.Automation.Host.Coordinates(%X%,%Y%); $Host.UI.RawUI.WindowSize = New-Object System.Management.Automation.Host.Size(%WIDTH%,%HEIGHT%)"

REM Run wrapper
wrapper.exe
