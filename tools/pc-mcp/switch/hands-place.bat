@echo off
rem Place an exe that may be running: kill, copy, compare (fc /b), retry up to 20 times. ASCII only.
rem usage: hands-place.bat <new.exe> <dest.exe>     log: %TEMP%\claude-hands-setup.txt
setlocal
set "LOG=%TEMP%\claude-hands-setup.txt"
set N=0
:again
set /a N+=1
taskkill /im "%~nx2" /f >nul 2>&1
ping -n 2 127.0.0.1 >nul
copy /y "%~1" "%~2" >nul 2>&1
fc /b "%~1" "%~2" >nul 2>&1
if not errorlevel 1 goto ok
>>"%LOG%" echo %DATE% %TIME% NG %~nx2 try %N%
tasklist /v /fi "imagename eq %~nx2" >>"%LOG%" 2>&1
if %N% lss 20 goto again
exit /b 1
:ok
>>"%LOG%" echo %DATE% %TIME% OK %~nx2 try %N%
exit /b 0
