# Trilium Clipboard Syncer

Trilium Clipboard Syncer 是一个将剪贴板内容自动同步到 Trilium 笔记的工具。

## 功能特点

- 自动监控剪贴板变化
- 将剪贴板内容追加到 Trilium 笔记中
- 支持配置同步间隔和内容过滤
- 支持 Windows 系统托盘图标
- 避免重复内容写入

## 安装

有两种方式安装和使用 Trilium Clipboard Syncer：

### 方法一：使用安装包安装（推荐）

1. 下载并运行安装程序 `trilium-clipboard-installer.exe`
2. 在安装过程中输入 Trilium 服务器地址和 ETAPI token
3. 完成安装后，程序会自动启动

### 方法二：便携式使用

1. 下载预编译的可执行文件
2. 创建配置文件 config.ini（参考下文配置说明）
3. 运行 trilium-clipboard.exe

## 依赖安装

确保已安装 Go 1.21 或更高版本。

```bash
go mod tidy
```

## 构建

### 自动构建

在 Windows 上运行构建脚本：

```cmd
build.bat
```

构建脚本会自动完成以下操作：
1. 从代码中提取版本号
2. 编译 Windows 可执行文件
3. （可选）使用 UPX 压缩减小文件大小
4. （可选）创建 Windows 安装包（需要安装 NSIS）

### 手动构建

```cmd
go build -ldflags="-s -w" -trimpath -o bin/trilium-clipboard.exe cmd/trilium-clipboard/main.go
```

## 命令行参数

- `-version` - 显示版本信息
- `-h` - 显示帮助信息

## Trilium 配置

1. 在 Trilium 中生成 ETAPI token：
   - 打开 Trilium
   - 进入 Options -> ETAPI
   - 点击 "Create new token"
   - 保存生成的 token

2. 配置 Trilium Clipboard Syncer：
   - 如果使用安装包安装，在安装过程中会提示输入配置
   - 如果便携式使用，需要创建 config.ini 文件：

```ini
[trilium]
url=http://127.0.0.1:8080/etapi
token=your_etapi_token_here

[app]
polling_interval_ms=2000
min_length=2
db_file=./history.db

[log]
level=info
```

## 使用说明

1. 确保 Trilium 服务正在运行
2. 运行 trilium-clipboard.exe
3. 程序会在系统托盘中显示图标
4. 复制文本到剪贴板，程序会自动将其同步到 Trilium

## 数据库和日志

- 历史记录保存在 history.db SQLite 数据库中
- 日志级别可通过 config.ini 中的 log.level 配置

## 停止程序

- 右键点击系统托盘图标，选择 "退出"
- 或者在任务管理器中结束进程

## 项目结构

```
├── cmd\trilium-clipboard      # 主程序入口
├── internal
│   ├── clipboard              # 剪贴板监控功能
│   ├── config                 # 配置管理
│   ├── database               # 数据库操作
│   ├── logger                 # 日志系统
│   ├── trilium                # Trilium API 接口
│   └── version                # 版本信息
├── build.bat                  # Windows 构建脚本
├── installer.nsi              # Windows 安装包脚本
└── README.md
```

