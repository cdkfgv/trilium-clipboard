@echo off
chcp 65001 >nul

REM Get version from version.go file
for /f "tokens=3 delims== " %%i in ('findstr "const Version" internal\version\version.go') do set VERSION=%%i
set VERSION=%VERSION:"=%
set VERSION=%VERSION: =%

if "%VERSION%"=="" (
    echo Failed to extract version from internal\version\version.go
    exit /b 1
)

set OUTPUT_NAME=trilium-clipboard-v%VERSION%-windows-amd64.exe
set OUTPUT_DIR=bin
set EXE_PATH=%OUTPUT_DIR%\%OUTPUT_NAME%

echo Building Trilium Clipboard Syncer v%VERSION% (Ultimate Optimized Version)...

if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

REM Generate icon resource if icon exists
if exist trilium-clipboard-icon.ico (
    echo Generating icon resource...
    go install github.com/akavel/rsrc@latest
    rsrc -ico trilium-clipboard-icon.ico -o cmd/trilium-clipboard/rsrc.syso
) else (
    echo No icon file found, building without icon...
)

go build -ldflags="-s -w" -trimpath -o "%EXE_PATH%" cmd\trilium-clipboard\main.go

REM Clean up temporary resource file
if exist cmd\trilium-clipboard\rsrc.syso del cmd\trilium-clipboard\rsrc.syso

if %errorlevel% neq 0 (
    echo Build failed!
    exit /b %errorlevel%
)

echo Build successful! Compressing with UPX...
for %%A in ("%EXE_PATH%") do set SIZE_BEFORE=%%~zA
set SIZE_BEFORE=%SIZE_BEFORE:,=%
echo Size before compression: %SIZE_BEFORE% bytes

upx --best --lzma "%EXE_PATH%"
if %errorlevel% neq 0 (
    echo UPX compression failed!
    exit /b %errorlevel%
)

for %%A in ("%EXE_PATH%") do set SIZE_AFTER=%%~zA
set SIZE_AFTER=%SIZE_AFTER:,=%
echo Size after compression: %SIZE_AFTER% bytes

if defined SIZE_BEFORE if defined SIZE_AFTER (
    set /a SAVED=(%SIZE_BEFORE% - %SIZE_AFTER%) * 100 / %SIZE_BEFORE% 2>nul
    if %errorlevel% equ 0 (
        echo Compression saved: %SAVED%%% 
    ) else (
        echo Compression calculation failed.
    )
)

echo Build and compression completed: %EXE_PATH%