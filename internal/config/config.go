package config

import (
	"net/http"
	"time"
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
		HTTPClient:        &http.Client{Timeout: 10 * time.Second},
	}
}
