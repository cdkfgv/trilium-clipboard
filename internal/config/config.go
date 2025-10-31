package config

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"gopkg.in/ini.v1"
)

// DefaultAppendSeparator 默认的笔记内容追加模板
// %s %s %s %s 分别代表：原内容、标签、时间戳、新内容
const DefaultAppendSeparator = "%s <hr> \n <h5>%s %s</h5> \n <pre><code>%s</code></pre>"

// DuplicateWindow 重复检测时间窗口（30分钟内）
const DuplicateWindow = "30 minutes"

// MaxLogLength 最大日志显示长度
const MaxLogLength = 200

// Config 应用配置结构体
type Config struct {
	TriliumURL        string
	APIToken          string
	PollingIntervalMS int
	MinLength         int
	DBFile            string
	Label             string
	GetDayNoteURL     string
	GetNoteContentURL string
	PutNoteContentURL string
	AppendSeparator   string
	LogLevel          string
	HTTPClient        *http.Client
}

// NewDefaultConfig 创建默认配置
func NewDefaultConfig() *Config {
	return &Config{
		TriliumURL:        "http://127.0.0.1:8080/etapi",
		APIToken:          "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
		PollingIntervalMS: 2000,
		MinLength:         2,
		DBFile:            "./history.db",
		Label:             "",
		GetDayNoteURL:     "/calendar/days/{date}",
		GetNoteContentURL: "/notes/{noteId}/content",
		PutNoteContentURL: "/notes/{noteId}/content",
		AppendSeparator:   DefaultAppendSeparator,
		LogLevel:          "info",
		HTTPClient:        &http.Client{Timeout: 10 * time.Second},
	}
}

// LoadFromFile 从配置文件加载配置
func LoadFromFile(filename string, log *zap.Logger) (*Config, error) {
	cfg := NewDefaultConfig()

	// 获取当前工作目录
	currentDir, err := os.Getwd()
	if err != nil {
		if log != nil {
			log.Warn("无法获取当前工作目录，使用相对路径", zap.Error(err))
		}
	} else {
		// 构建配置文件的完整路径
		filename = filepath.Join(currentDir, filename)
		if log != nil {
			log.Debug("配置文件完整路径", zap.String("path", filename))
		}
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		if log != nil {
			log.Info("配置文件不存在，使用默认配置", zap.String("filename", filename))
		}
		return cfg, nil
	}

	// 读取配置文件
	iniCfg, err := ini.Load(filename)
	if err != nil {
		return nil, err
	}

	// 读取 Trilium 配置
	triliumSection := iniCfg.Section("trilium")
	if triliumSection.HasKey("url") {
		cfg.TriliumURL = triliumSection.Key("url").String()
	}
	if triliumSection.HasKey("token") {
		cfg.APIToken = triliumSection.Key("token").String()
	}

	// 读取应用配置
	appSection := iniCfg.Section("app")
	if appSection.HasKey("polling_interval_ms") {
		if val, err := appSection.Key("polling_interval_ms").Int(); err == nil {
			cfg.PollingIntervalMS = val
		}
	}
	if appSection.HasKey("min_length") {
		if val, err := appSection.Key("min_length").Int(); err == nil {
			cfg.MinLength = val
		}
	}
	if appSection.HasKey("db_file") {
		cfg.DBFile = appSection.Key("db_file").String()
	}

	// 读取日志配置
	logSection := iniCfg.Section("log")
	if logSection.HasKey("level") {
		cfg.LogLevel = logSection.Key("level").String()
	}

	if log != nil {
		log.Info("成功加载配置文件", zap.String("filename", filename))
	}

	return cfg, nil
}
