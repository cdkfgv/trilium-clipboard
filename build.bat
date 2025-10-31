@echo off
REM Trilium Clipboard Syncer - Windows Build Script

REM Set code page to UTF-8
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

echo ========================================
echo Trilium Clipboard Syncer Builder v%VERSION%
echo ========================================
echo.

REM Ask user if they want to use UPX compression
set USE_UPX=N
echo Do you want to use UPX compression? (This will significantly reduce the file size)
echo Note: You need to have UPX installed and in your PATH for this to work.
set /p USE_UPX="Enter Y for Yes or N for No (default N): "
if /i "%USE_UPX%"=="Y" (
    set USE_UPX=Y
) else (
    set USE_UPX=N
)

echo.
echo Building Trilium Clipboard Syncer v%VERSION%...
if "%USE_UPX%"=="Y" (
    echo UPX compression: ENABLED
) else (
    set USE_UPX=N
    echo UPX compression: DISABLED
)
echo.

REM Set output directory
set OUTPUT_DIR=bin
set EXE_PATH=%OUTPUT_DIR%\%OUTPUT_NAME%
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
    rsrc -ico trilium-clipboard-icon.ico -o cmd\trilium-clipboard\rsrc.syso
    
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
go build -ldflags="-s -w" -trimpath -o "%EXE_PATH%" .\cmd\trilium-clipboard

REM Check if build was successful
if ERRORLEVEL 1 (
    echo.
    echo Build failed, please check error messages.
    exit /b 1
)

REM Show the resulting executable info
echo.
echo Build successful! Executable located at: %EXE_PATH%
echo.

REM Display file size before compression (if applicable)
set SIZE_BEFORE=
for %%A in ("%EXE_PATH%") do set SIZE_BEFORE=%%~zA
if defined SIZE_BEFORE (
    set SIZE_BEFORE=%SIZE_BEFORE:,=%
    echo Executable file size: %SIZE_BEFORE% bytes
) else (
    echo Unable to determine file size
    set SIZE_BEFORE=0
)

REM UPX compression if selected
if "%USE_UPX%"=="Y" (
    echo.
    echo Compressing with UPX...
    if defined SIZE_BEFORE (
        echo Size before compression: %SIZE_BEFORE% bytes
    )
    
    upx --best --lzma "%EXE_PATH%"
    if ERRORLEVEL 1 (
        echo UPX compression failed! Continuing without compression.
        goto after_compression
    )
    
    echo UPX compression completed.
)

:after_compression

echo.
echo Creating installer...
REM Try to build installer, skip if NSIS is not available
(
    makensis installer.nsi >nul 2>&1
    if NOT ERRORLEVEL 1 (
        echo Installer created successfully: bin\trilium-clipboard-installer.exe
    ) else (
        echo Warning: NSIS not found or installer creation failed. Skipping installer creation.
        echo To create an installer, please install NSIS from http://nsis.sourceforge.net/
    )
) || (
    echo Warning: NSIS not found or installer creation failed. Skipping installer creation.
    echo To create an installer, please install NSIS from http://nsis.sourceforge.net/
)

echo.
echo Build completed successfully!
echo Executable: %OUTPUT_DIR%\%OUTPUT_NAME%
echo.
echo To run the program, execute the following command:
echo   %OUTPUT_DIR%\%OUTPUT_NAME%
echo.
echo To view available parameters, execute the following command:
echo   %OUTPUT_DIR%\%OUTPUT_NAME% -h

REM Clean up temporary resource file
if exist cmd\trilium-clipboard\rsrc.syso (
    echo Cleaning up temporary resource file...
    del cmd\trilium-clipboard\rsrc.syso
)