# Trilium 剪贴板同步工具

这是一个将剪贴板内容自动同步到 Trilium 笔记的工具。它可以监控系统剪贴板的变化，并将新的剪贴板内容自动追加到 Trilium 的当日笔记中。

**版本：0.1.0**

## 功能特性

- 实时监控系统剪贴板
- 自动将剪贴板内容同步到 Trilium 当日笔记
- 去重机制，避免重复内容上传
- 支持配置文件和命令行参数
- 多级日志记录（控制台和文件）
- 启动时自动检测 Trilium 连接状态
- 获取并显示 Trilium 版本信息
- 可自定义可执行文件图标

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

## 配置文件

项目支持通过 `config.ini` 文件进行配置。如果未提供配置文件，则使用默认配置。

示例配置文件：
```ini
[trilium]
url=http://192.168.31.250:8280/etapi
token=b48jiHlkNdJB_2cwcO/ex+hwlaYMe4O3fyre4ZTARdSNfIDBGGLI6Hr8=

[app]
polling_interval_ms=2000
min_length=2
db_file=./history.db

[log]
level=info
```

配置优先级：命令行参数 > 配置文件 > 默认值

## 构建和运行

### 使用编译脚本

项目提供了构建脚本来简化构建过程：

```bash
# Windows Command Prompt
build.bat

# 终极优化构建（包含UPX压缩）
# Windows Command Prompt
build-ultimate.bat
```

构建后的可执行文件将命名为 `trilium-clipboard-v<版本号>-windows-amd64.exe` 格式。

### 自定义图标

要为可执行文件添加自定义图标：

1. 准备一个 ICO 格式的图标文件
2. 将图标文件命名为 `trilium-clipboard-icon.ico`
3. 将图标文件放置在项目根目录下
4. 运行构建脚本，图标将自动嵌入到可执行文件中

### 手动构建
```bash
# 基础构建
go build -o bin/trilium-clipboard-v0.1.0-windows-amd64.exe cmd/trilium-clipboard/main.go

# 优化构建（减小文件体积）
go build -ldflags="-s -w" -trimpath -o bin/trilium-clipboard-v0.1.0-windows-amd64.exe cmd/trilium-clipboard/main.go

# 终极优化构建（UPX压缩）
go build -ldflags="-s -w" -trimpath -o bin/trilium-clipboard-v0.1.0-windows-amd64.exe cmd/trilium-clipboard/main.go
upx --best --lzma bin/trilium-clipboard-v0.1.0-windows-amd64.exe
```

### 运行
```bash
# 使用默认配置运行
go run cmd/trilium-clipboard/main.go

# 或者使用编译后的可执行文件
./bin/trilium-clipboard-v0.1.0-windows-amd64.exe

# 查看版本信息
./bin/trilium-clipboard-v0.1.0-windows-amd64.exe -version
```

### 命令行参数

- `-url string`: Trilium ETAPI 基础 URL (默认 "http://127.0.0.1:8080/etapi")
- `-token string`: ETAPI 授权令牌
- `-interval int`: 轮询间隔（毫秒）(默认 2000)
- `-min-length int`: 处理内容的最小长度 (默认 2)
- `-db string`: SQLite 数据库文件路径 (默认 "./history.db")
- `-label string`: 自定义标签（默认使用主机名）
- `-separator string`: 内容追加格式字符串
- `-version`: 显示版本信息并退出

## 日志系统

应用会同时将日志输出到控制台和文件。日志文件按日期分割，格式为 `yyyy-mm-dd.log`。
支持的日志级别：
- debug: 调试信息
- info: 一般信息（默认）
- warn: 警告信息
- error: 错误信息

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

## 停止运行

按 `Ctrl+C` 可以优雅地停止程序。

## 项目结构

```
trilium-clipboard/
├── config.ini                # 配置文件（可选）
├── trilium-clipboard-icon.ico # 可执行文件图标（可选）
├── build.bat                 # Windows 基础构建脚本
├── build-ultimate.bat        # Windows 终极优化构建脚本（含UPX压缩）
├── cmd/                      # 主程序入口
│   └── trilium-clipboard/    # 主应用程序
│       └── main.go           # 应用程序入口文件
├── internal/                 # 内部包（私有代码）
│   ├── config/               # 配置相关代码
│   ├── logger/               # 日志相关代码
│   ├── database/             # 数据库操作代码
│   ├── clipboard/            # 剪贴板操作代码
│   ├── trilium/              # Trilium API 客户端代码
│   └── version/              # 版本信息
├── go.mod                    # Go 模块定义文件
└── go.sum                    # 依赖校验文件
```