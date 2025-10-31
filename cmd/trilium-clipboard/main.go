package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trilium-clipboard/internal/clipboard"
	"trilium-clipboard/internal/config"
	"trilium-clipboard/internal/database"
	"trilium-clipboard/internal/logger"
	"trilium-clipboard/internal/trilium"
	"trilium-clipboard/internal/version"

	"go.uber.org/zap"
	"golang.org/x/sys/windows/svc"
)

func main() {
	// 检查是否作为 Windows 服务运行
	isService, err := svc.IsWindowsService()
	if err != nil {
		fmt.Printf("Failed to determine if we are running in service mode: %v\n", err)
		os.Exit(1)
	}

	if isService {
		// 作为服务运行
		runService("trilium-clipboard", false)
		return
	}

	// 作为普通应用程序运行
	runApplication()
}

// runService 是 Windows 服务入口点的占位符函数
// 为了简化代码，我们暂时将其设置为直接运行应用程序
func runService(name string, isDebug bool) {
	// 在实际实现中，这里应该处理 Windows 服务逻辑
	// 目前我们只是简单地运行应用程序
	runApplication()
}

func runApplication() {
	// 解析命令行参数
	versionFlag := flag.Bool("version", false, "Print version information and exit")

	// 初始化配置（先创建一个临时logger用于加载配置）
	tempLogger, _ := zap.NewProduction()
	cfg, err := config.LoadFromFile("config.ini", tempLogger)
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 命令行参数覆盖
	flag.StringVar(&cfg.TriliumURL, "url", cfg.TriliumURL, "Trilium ETAPI base URL")
	flag.StringVar(&cfg.APIToken, "token", cfg.APIToken, "ETAPI Authorization Token")
	flag.IntVar(&cfg.PollingIntervalMS, "interval", cfg.PollingIntervalMS, "Polling interval in milliseconds")
	flag.IntVar(&cfg.MinLength, "min-length", cfg.MinLength, "Minimum clipboard content length to process")
	flag.StringVar(&cfg.DBFile, "db", cfg.DBFile, "SQLite database file path")
	flag.StringVar(&cfg.Label, "label", cfg.Label, "Custom label for uploaded entries (default: hostname)")
	flag.StringVar(&cfg.AppendSeparator, "separator", cfg.AppendSeparator, "Format string for appending content: %s %s %s %s -> [old][label][time][content]")

	flag.Parse()

	// 如果指定了-version参数，则只打印版本信息并退出
	if *versionFlag {
		fmt.Printf("Trilium Clipboard Syncer v%s\n", version.Version)
		return
	}

	// 初始化日志
	log, err := logger.NewLogger(cfg.LogLevel)
	if err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	// 如果命令行参数中提供了配置，则保存到配置文件
	if len(os.Args) > 1 {
		// 检查是否有除程序名和-version以外的参数
		hasConfigArgs := false
		for _, arg := range os.Args[1:] {
			if arg != "-version" && arg != "--version" {
				hasConfigArgs = true
				break
			}
		}
		
		if hasConfigArgs {
			if err := cfg.SaveToFile("config.ini", log.Logger); err != nil {
				log.Warn("无法保存配置到文件", zap.Error(err))
			} else {
				log.Info("已将命令行参数保存到配置文件")
			}
		}
	}

	// 打印启动信息
	log.Info("📋 Trilium Clipboard Syncer Started",
		zap.String("version", version.Version),
		zap.String("trilium_url", cfg.TriliumURL),
		zap.Int("interval_ms", cfg.PollingIntervalMS),
		zap.Int("min_length", cfg.MinLength),
		zap.String("db_file", cfg.DBFile),
		zap.String("label", cfg.Label),
	)

	// 初始化Trilium客户端
	triliumClient := trilium.NewClient(cfg, log)

	// 获取 Trilium 版本信息
	appInfo, err := triliumClient.GetAppInfo()
	if err != nil {
		log.Warn("获取 Trilium 应用信息失败", zap.Error(err))
	} else {
		log.Info("Trilium 应用信息",
			zap.String("version", appInfo.AppVersion),
			zap.String("buildDate", appInfo.BuildDate),
			zap.String("dataDirectory", appInfo.DataDirectory),
		)
	}

	// 初始化数据库
	db, err := database.NewDatabase(cfg.DBFile, log)
	if err != nil {
		log.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer db.Close()

	log.Info("Listening to clipboard...", zap.String("hint", "Press Ctrl+C to exit"))

	// 创建一个通道来捕获系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动轮询
	ticker := time.NewTicker(time.Duration(cfg.PollingIntervalMS) * time.Millisecond)
	defer ticker.Stop()

	// 主循环
	for {
		select {
		case <-ticker.C:
			processClipboard(log, cfg, db, triliumClient)
		case <-sigChan:
			log.Info("Shutting down...")
			return
		}
	}
}

func processClipboard(log *logger.Logger, cfg *config.Config, db *database.DB, client *trilium.Client) {
	content, err := clipboard.GetClipboard(log)
	if err != nil {
		log.Warn("Failed to get clipboard", zap.Error(err))
		return
	}
	if content == "" {
		return
	}
	if len(content) < cfg.MinLength {
		log.Debug("Content too short", zap.Int("length", len(content)), zap.Int("min", cfg.MinLength))
		return
	}

	isDup, err := db.IsDuplicate(content)
	if err != nil {
		log.Warn("Failed to check duplicate", zap.Error(err))
		return
	}
	if isDup {
		log.Debug("Duplicate content skipped", zap.String("content", log.Truncate(content, 100)))
		return
	}

	log.Info("New clipboard content detected", zap.String("content", log.Truncate(content, 150)))

	// 上传到 Trilium
	if err := client.UploadClipboardContent(content); err != nil {
		log.Error("Upload failed", zap.Error(err))
		_ = db.SaveClipboardRecord(content, "error")
		return
	}

	// 保存记录
	if err := db.SaveClipboardRecord(content, "uploaded"); err != nil {
		log.Error("Failed to save record", zap.Error(err))
	}

	log.Info("✅ Clipboard content uploaded and recorded")
}