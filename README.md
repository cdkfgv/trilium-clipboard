# Trilium 剪贴板同步工具

这是一个将剪贴板内容自动同步到 Trilium 笔记的工具。它可以监控系统剪贴板的变化，并将新的剪贴板内容自动追加到 Trilium 的当日笔记中。

## 功能特性

- 实时监控系统剪贴板
- 自动将剪贴板内容同步到 Trilium 当日笔记
- 去重机制，避免重复内容上传
- 支持 Windows、macOS 和 Linux 系统
- 可配置的同步间隔和内容过滤
- 本地 SQLite 数据库记录同步历史

## 安装依赖

在运行此工具之前，需要安装以下依赖：

### Windows
```powershell
# PowerShell 剪贴板访问已内置支持
```

### macOS
```bash
# pbpaste 剪贴板访问已内置支持
```

### Linux
```bash
sudo apt-get install xclip
# 或者
sudo yum install xclip
```

## 构建和运行

### 使用编译脚本

项目提供了构建脚本来简化构建过程：

```bash
# Unix-like systems (macOS, Linux) including Git Bash on Windows
./build.sh

# Windows Command Prompt
build.bat
```

### 手动构建
```bash
# 基础构建
go build -o bin/trilium-clipboard cmd/trilium-clipboard/main.go

# 优化构建（减小文件体积）
go build -ldflags="-s -w" -trimpath -o bin/trilium-clipboard cmd/trilium-clipboard/main.go

# 如果安装了UPX，还可以进一步压缩
upx --best --lzma bin/trilium-clipboard
```

### 运行
```bash
# 使用默认配置运行
go run cmd/trilium-clipboard/main.go

# 或者使用编译后的可执行文件
./bin/trilium-clipboard
```

### 命令行参数

- `-url string`: Trilium ETAPI 基础 URL (默认 "http://192.168.31.250:8280/etapi")
- `-token string`: ETAPI 授权令牌
- `-interval int`: 轮询间隔（毫秒）(默认 2000)
- `-min-length int`: 处理内容的最小长度 (默认 2)
- `-db string`: SQLite 数据库文件路径 (默认 "./history.db")
- `-label string`: 自定义标签（默认使用主机名）
- `-separator string`: 内容追加格式字符串

## 配置 Trilium

1. 在 Trilium 中创建一个 ETAPI 令牌
2. 确保 Trilium 服务器正在运行并可访问
3. 将令牌和服务器地址配置到本工具中

## 使用说明

1. 启动工具后，它会在后台持续监控剪贴板
2. 当检测到新的剪贴板内容时，会自动上传到 Trilium 当日笔记
3. 每条内容会以时间戳和主机名（或自定义标签）作为标识
4. 30分钟内相同的内容会被自动过滤，避免重复上传

## 数据库

工具使用 SQLite 数据库（默认为 history.db）来记录已上传的内容，以实现去重功能。

## 日志

工具会在控制台输出运行日志，包括：
- 启动信息
- 剪贴板内容检测
- 上传成功/失败状态
- 错误信息

## 停止运行

按 `Ctrl+C` 可以优雅地停止程序。

## 项目结构

```
trilium-clipboard/
├── build.sh                  # Unix-like 系统构建脚本 (包括 Git Bash)
├── build.bat                 # Windows 基础构建脚本
├── cmd/                      # 主程序入口
│   └── trilium-clipboard/    # 主应用程序
│       └── main.go           # 应用程序入口文件
├── internal/                 # 内部包（私有代码）
│   ├── config/               # 配置相关代码
│   ├── logger/               # 日志相关代码
│   ├── database/             # 数据库操作代码
│   ├── clipboard/            # 剪贴板操作代码
│   └── trilium/              # Trilium API 客户端代码
├── go.mod                    # Go 模块定义文件
└── go.sum                    # 依赖校验文件
```