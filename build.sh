#!/bin/bash

# Trilium Clipboard Syncer - Build Script for Unix-like systems

echo "正在构建 Trilium Clipboard Syncer..."
echo

# 设置输出目录
OUTPUT_DIR="bin"
mkdir -p "$OUTPUT_DIR"

# 构建可执行文件
echo "正在编译可执行文件..."
go build -ldflags="-s -w" -trimpath -o "$OUTPUT_DIR"/trilium-clipboard ./cmd/trilium-clipboard

if [ $? -eq 0 ]; then
    echo
    echo "构建成功！可执行文件位于: $OUTPUT_DIR/trilium-clipboard"
    echo
    
    # 显示文件大小
    size=$(du -h "$OUTPUT_DIR/trilium-clipboard" | cut -f1)
    echo "文件大小: $size"
    
    echo
    echo "要运行程序，请执行以下命令:"
    echo "  ./$OUTPUT_DIR/trilium-clipboard"
    echo
    echo "要查看可用参数，请执行以下命令:"
    echo "  ./$OUTPUT_DIR/trilium-clipboard -h"
else
    echo
    echo "构建失败，请检查错误信息。"
    exit 1
fi