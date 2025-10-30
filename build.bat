@echo off
REM Trilium Clipboard Syncer - Windows Build Script

echo 正在构建 Trilium Clipboard Syncer...
echo.

REM 设置输出目录
set OUTPUT_DIR=bin
if not exist %OUTPUT_DIR% mkdir %OUTPUT_DIR%

REM 构建 Windows 可执行文件（优化版本）
echo 正在编译优化版 Windows 可执行文件...
go build -ldflags="-s -w" -trimpath -o %OUTPUT_DIR%\trilium-clipboard.exe cmd\trilium-clipboard\main.go

if %ERRORLEVEL% EQU 0 (
    echo.
    echo 构建成功！可执行文件位于: %OUTPUT_DIR%\trilium-clipboard.exe
    echo.
    REM 显示文件大小
    for %%A in ("%OUTPUT_DIR%\trilium-clipboard.exe") do (
        echo 文件大小: %%~zA 字节
    )
    echo.
    echo 要运行程序，请执行以下命令:
    echo   %OUTPUT_DIR%\trilium-clipboard.exe
    echo.
    echo 要查看可用参数，请执行以下命令:
    echo   %OUTPUT_DIR%\trilium-clipboard.exe -h
) else (
    echo.
    echo 构建失败，请检查错误信息。
    exit /b %ERRORLEVEL%
)