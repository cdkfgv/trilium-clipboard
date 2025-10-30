package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trilium-clipboard/internal/config"
	"trilium-clipboard/internal/logger"
	"trilium-clipboard/internal/database"
	"trilium-clipboard/internal/clipboard"
	"trilium-clipboard/internal/trilium"
	"go.uber.org/zap"
)

func main() {
	// 初始化日志
	log, err := logger.NewLogger()
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	// 初始化配置
	cfg := config.NewDefaultConfig()

	// 命令行参数覆盖
	flag.StringVar(&cfg.TriliumURL, "url", cfg.TriliumURL, "Trilium ETAPI base URL")
	flag.StringVar(&cfg.APIToken, "token", cfg.APIToken, "ETAPI Authorization Token")
	flag.IntVar(&cfg.PollingIntervalMS, "interval", cfg.PollingIntervalMS, "Polling interval in milliseconds")
	flag.IntVar(&cfg.MinLength, "min-length", cfg.MinLength, "Minimum clipboard content length to process")
	flag.StringVar(&cfg.DBFile, "db", cfg.DBFile, "SQLite database file path")
	flag.StringVar(&cfg.Label, "label", cfg.Label, "Custom label for uploaded entries (default: hostname)")
	flag.StringVar(&cfg.AppendSeparator, "separator", cfg.AppendSeparator, "Format string for appending content: %s %s %s %s -> [old][label][time][content]")

	flag.Parse()

	// 打印启动信息
	log.Info("📋 Trilium Clipboard Syncer Started",
		zap.String("trilium_url", cfg.TriliumURL),
		zap.Int("interval_ms", cfg.PollingIntervalMS),
		zap.Int("min_length", cfg.MinLength),
		zap.String("db_file", cfg.DBFile),
		zap.String("label", cfg.Label),
	)

	// 初始化数据库
	db, err := database.NewDatabase(cfg.DBFile, log)
	if err != nil {
		log.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer db.Close()

	// 初始化Trilium客户端
	client := trilium.NewClient(cfg, log)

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
			processClipboard(log, cfg, db, client)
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