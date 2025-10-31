@echo off
REM Trilium Clipboard Syncer - Windows Build Script

REM Get version from version.go file
for /f "tokens=3 delims== " %%i in ('findstr "const Version" internal\version\version.go') do set VERSION=%%i
set VERSION=%VERSION:"=%
set VERSION=%VERSION: =%

if "%VERSION%"=="" (
    echo Failed to extract version from internal\version\version.go
    exit /b 1
)

set OUTPUT_NAME=trilium-clipboard-v%VERSION%-windows-amd64.exe

echo Building Trilium Clipboard Syncer v%VERSION%...
echo.
REM Set output directory
set OUTPUT_DIR=bin
if not exist %OUTPUT_DIR% mkdir %OUTPUT_DIR%

REM Generate icon resource if icon exists
if exist trilium-clipboard-icon.ico (
    echo Generating icon resource...
    echo Found icon file: trilium-clipboard-icon.ico
    echo Icon file size:
    for %%A in (trilium-clipboard-icon.ico) do echo %%~zA bytes
    
    REM Clean any existing resource file
    if exist cmd\trilium-clipboard\rsrc.syso del cmd\trilium-clipboard\rsrc.syso
    
    go install github.com/akavel/rsrc@latest
    rsrc -ico trilium-clipboard-icon.ico -o cmd/trilium-clipboard/rsrc.syso
    
    REM Check if rsrc.syso was created
    if exist cmd\trilium-clipboard\rsrc.syso (
        echo Successfully generated rsrc.syso
        echo Resource file size: 
        for %%A in (cmd\trilium-clipboard\rsrc.syso) do echo %%~zA bytes
    ) else (
        echo Failed to generate rsrc.syso
    )
) else (
    echo No icon file found, building without icon...
)

REM Build Windows executable (optimized version)
echo Compiling optimized Windows executable...
go build -ldflags="-s -w" -trimpath -o %OUTPUT_DIR%\%OUTPUT_NAME% cmd\trilium-clipboard\main.go

REM Show the resulting executable info
if %ERRORLEVEL% EQU 0 (
    echo.
    echo Build successful! Executable located at: %OUTPUT_DIR%\%OUTPUT_NAME%
    echo.
    REM Display file size
    for %%A in ("%OUTPUT_DIR%\%OUTPUT_NAME%") do (
        echo Executable file size: %%~zA bytes
    )
    echo.
    echo To run the program, execute the following command:
    echo   %OUTPUT_DIR%\%OUTPUT_NAME%
    echo.
    echo To view available parameters, execute the following command:
    echo   %OUTPUT_DIR%\%OUTPUT_NAME% -h
) else (
    echo.
    echo Build failed, please check error messages.
    exit /b %ERRORLEVEL%
)

REM Clean up temporary resource file
if exist cmd\trilium-clipboard\rsrc.syso (
    echo Cleaning up temporary resource file...
    del cmd\trilium-clipboard\rsrc.syso
)