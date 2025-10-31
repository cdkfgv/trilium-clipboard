package config

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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
	// 获取用户 AppData 目录
	appDataDir, err := os.UserConfigDir()
	if err != nil {
		// 如果无法获取用户配置目录，则使用当前目录
		appDataDir = "."
	}
	
	// 构建默认数据库文件路径
	defaultDBFile := filepath.Join(appDataDir, "TriliumClipboard", "history.db")

	return &Config{
		TriliumURL:        "http://127.0.0.1:8080/etapi",
		APIToken:          "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
		PollingIntervalMS: 2000,
		MinLength:         2,
		DBFile:            defaultDBFile,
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
		// 生成默认配置文件
		if err := generateDefaultConfigFile(filename, cfg, log); err != nil {
			if log != nil {
				log.Warn("无法生成默认配置文件", zap.Error(err))
			}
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

// generateDefaultConfigFile 生成默认配置文件
func generateDefaultConfigFile(filename string, cfg *Config, log *zap.Logger) error {
	// 创建配置文件对象
	iniCfg := ini.Empty()
	
	// 创建 trilium 部分
	triliumSection, err := iniCfg.NewSection("trilium")
	if err != nil {
		return err
	}
	
	// 添加 trilium 配置项
	_, err = triliumSection.NewKey("url", cfg.TriliumURL)
	if err != nil {
		return err
	}
	
	_, err = triliumSection.NewKey("token", cfg.APIToken)
	if err != nil {
		return err
	}
	
	// 创建 app 部分
	appSection, err := iniCfg.NewSection("app")
	if err != nil {
		return err
	}
	
	// 添加 app 配置项
	_, err = appSection.NewKey("polling_interval_ms", strconv.Itoa(cfg.PollingIntervalMS))
	if err != nil {
		return err
	}
	
	_, err = appSection.NewKey("min_length", strconv.Itoa(cfg.MinLength))
	if err != nil {
		return err
	}
	
	_, err = appSection.NewKey("db_file", cfg.DBFile)
	if err != nil {
		return err
	}
	
	// 创建 log 部分
	logSection, err := iniCfg.NewSection("log")
	if err != nil {
		return err
	}
	
	// 添加 log 配置项
	_, err = logSection.NewKey("level", cfg.LogLevel)
	if err != nil {
		return err
	}
	
	// 保存配置文件
	err = iniCfg.SaveTo(filename)
	if err != nil {
		return err
	}
	
	if log != nil {
		log.Info("已生成默认配置文件", zap.String("filename", filename))
	}
	
	return nil
}

// SaveToFile 将配置保存到文件
func (c *Config) SaveToFile(filename string, log *zap.Logger) error {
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
	
	// 创建配置文件对象
	iniCfg := ini.Empty()
	
	// 创建 trilium 部分
	triliumSection, err := iniCfg.NewSection("trilium")
	if err != nil {
		return err
	}
	
	// 添加 trilium 配置项
	_, err = triliumSection.NewKey("url", c.TriliumURL)
	if err != nil {
		return err
	}
	
	_, err = triliumSection.NewKey("token", c.APIToken)
	if err != nil {
		return err
	}
	
	// 创建 app 部分
	appSection, err := iniCfg.NewSection("app")
	if err != nil {
		return err
	}
	
	// 添加 app 配置项
	_, err = appSection.NewKey("polling_interval_ms", fmt.Sprintf("%d", c.PollingIntervalMS))
	if err != nil {
		return err
	}
	
	_, err = appSection.NewKey("min_length", fmt.Sprintf("%d", c.MinLength))
	if err != nil {
		return err
	}
	
	_, err = appSection.NewKey("db_file", c.DBFile)
	if err != nil {
		return err
	}
	
	// 创建 log 部分
	logSection, err := iniCfg.NewSection("log")
	if err != nil {
		return err
	}
	
	// 添加 log 配置项
	_, err = logSection.NewKey("level", c.LogLevel)
	if err != nil {
		return err
	}
	
	// 保存配置文件
	err = iniCfg.SaveTo(filename)
	if err != nil {
		return err
	}
	
	if log != nil {
		log.Info("配置已保存到文件", zap.String("filename", filename))
	}
	
	return nil
}