package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/glebarez/sqlite"
	"trilium-clipboard/internal/logger"
	"go.uber.org/zap"
)

// DB 数据库结构体
type DB struct {
	*sql.DB
	logger *logger.Logger
}

// NewDatabase 创建并初始化数据库
func NewDatabase(dbFile string, l *logger.Logger) (*DB, error) {
	l.Info("Initializing database", zap.String("db_file", dbFile))

	// 确保数据库文件的目录存在
	dbDir := filepath.Dir(dbFile)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// 确保使用 UTF-8 编码打开数据库
	db, err := sql.Open("sqlite", dbFile+"?_pragma=encoding(\"UTF-8\")")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// 测试连接
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// 设置 UTF-8 编码 (额外保险)
	if _, err = db.Exec("PRAGMA encoding = 'UTF-8'"); err != nil {
		return nil, fmt.Errorf("failed to set encoding: %w", err)
	}

	// 创建表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS clipboard_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		status TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_timestamp ON clipboard_records(timestamp);
	`
	if _, err = db.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	l.Info("Database initialized successfully")
	return &DB{db, l}, nil
}

// IsDuplicate 检查最近 30 分钟内是否有相同内容已记录
func (d *DB) IsDuplicate(content string) (bool, error) {
	trimmed := trimContent(content)
	if trimmed == "" {
		return true, nil
	}

	query := fmt.Sprintf(`
		SELECT content FROM clipboard_records 
		WHERE timestamp > datetime('now', '-%s') 
		ORDER BY timestamp DESC LIMIT 10`, "30 minutes")

	rows, err := d.DB.Query(query)
	if err != nil {
		return false, fmt.Errorf("failed to query history: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var prev string
		if err := rows.Scan(&prev); err != nil {
			continue
		}
		if trimContent(prev) == trimmed {
			d.logger.Debug("Duplicate content detected", zap.String("content", d.logger.Truncate(trimmed, 100)))
			return true, nil
		}
	}
	return false, nil
}

// SaveClipboardRecord 将处理结果记录到 SQLite
func (d *DB) SaveClipboardRecord(content, status string) error {
	_, err := d.DB.Exec(`INSERT INTO clipboard_records (content, status) VALUES (?, ?)`, content, status)
	if err != nil {
		d.logger.Error("Failed to save clipboard record", zap.Error(err), zap.String("status", status))
	} else {
		d.logger.Debug("Clipboard record saved", zap.String("status", status), zap.String("content", d.logger.Truncate(content, 100)))
	}
	return err
}

func trimContent(content string) string {
	// 简单实现，实际可能需要更复杂的清理逻辑
	return strings.TrimSpace(content)
}