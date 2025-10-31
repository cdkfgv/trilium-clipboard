package trilium

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"trilium-clipboard/internal/config"
	"trilium-clipboard/internal/logger"
	"go.uber.org/zap"
)

// Client Trilium客户端结构
type Client struct {
	config *config.Config
	logger *logger.Logger
}

// AppInfo Trilium应用信息结构
type AppInfo struct {
	AppVersion     string `json:"appVersion"`
	BuildDate      string `json:"buildDate"`
	BuildRevision  string `json:"buildRevision"`
	DataDirectory  string `json:"dataDirectory"`
	// 其他可能的字段可以按需添加
}

// NewClient 创建Trilium客户端
func NewClient(cfg *config.Config, l *logger.Logger) *Client {
	return &Client{
		config: cfg,
		logger: l,
	}
}

// GetAppInfo 获取Trilium应用信息
func (c *Client) GetAppInfo() (*AppInfo, error) {
	url := c.config.TriliumURL + "/app-info"
	c.logger.Debug("Fetching Trilium app info", zap.String("url", url))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIToken)

	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("get app info failed: %s", errMsg)
	}

	var appInfo AppInfo
	if err = json.NewDecoder(resp.Body).Decode(&appInfo); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	return &appInfo, nil
}

var (
	cachedNoteID string
	cachedDate   string
)

// GetDayNote 根据当前日期获取 Trilium 的日笔记 ID，带缓存机制
func (c *Client) GetDayNote() (string, error) {
	now := time.Now()
	currentDate := now.Format("2006-01-02") // 标准日期格式

	// 检查缓存
	if cachedNoteID != "" && cachedDate == currentDate {
		c.logger.Debug("Using cached note ID", zap.String("note_id", cachedNoteID))
		return cachedNoteID, nil
	}

	url := c.config.TriliumURL + strings.ReplaceAll(c.config.GetDayNoteURL, "{date}", currentDate)
	c.logger.Info("Fetching day note ID", zap.String("date", currentDate), zap.String("url", url))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIToken)

	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		return "", fmt.Errorf("get day note failed: %s", errMsg)
	}

	var result struct {
		NoteID string `json:"noteId"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode JSON: %w", err)
	}

	if result.NoteID == "" {
		return "", fmt.Errorf("received empty noteId from API")
	}

	// 更新缓存
	cachedNoteID = result.NoteID
	cachedDate = currentDate
	c.logger.Debug("Day note ID retrieved", zap.String("note_id", result.NoteID))
	return result.NoteID, nil
}

// GetNoteContent 通过 noteId 获取笔记的原始内容
func (c *Client) GetNoteContent(noteId string) (string, error) {
	url := c.config.TriliumURL + strings.ReplaceAll(c.config.GetNoteContentURL, "{noteId}", noteId)
	c.logger.Debug("Fetching note content", zap.String("note_id", noteId))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIToken)
	req.Header.Set("Accept", "text/plain")
	// 明确设置接受 UTF-8 编码
	req.Header.Set("Accept-Charset", "utf-8")

	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get note content failed: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	content := string(body)
	c.logger.Debug("Note content retrieved", zap.Int("content_length", len(content)))
	return content, nil
}

// GetLabel 返回用于标记上传来源的标签
func (c *Client) GetLabel() (string, error) {
	if c.config.Label != "" {
		return c.config.Label, nil
	}
	hostname, err := os.Hostname()
	if err != nil {
		c.logger.Warn("Failed to get hostname, using 'unknown'", zap.Error(err))
		return "unknown", nil
	}
	return hostname, nil
}

// PutNoteContent 将新内容写入指定 noteId 的笔记
func (c *Client) PutNoteContent(noteId, content string) error {
	url := c.config.TriliumURL + strings.ReplaceAll(c.config.PutNoteContentURL, "{noteId}", noteId)
	c.logger.Debug("Updating note content", zap.String("note_id", noteId))

	// 转换内容为 UTF-8 字节流
	contentReader := strings.NewReader(content)

	req, err := http.NewRequest("PUT", url, contentReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIToken)
	// 明确设置内容类型和字符编码为 UTF-8
	req.Header.Set("Content-Type", "text/plain;charset=UTF-8")

	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("update note failed: HTTP %d", resp.StatusCode)
	}

	c.logger.Debug("Note updated successfully", zap.String("note_id", noteId))
	return nil
}

// UploadClipboardContent 获取当日笔记，拼接新内容并更新
func (c *Client) UploadClipboardContent(content string) error {
	c.logger.Info("Uploading to Trilium", zap.String("content", c.logger.Truncate(content, config.MaxLogLength)))

	noteId, err := c.GetDayNote()
	if err != nil {
		return fmt.Errorf("failed to get day note: %w", err)
	}

	existingContent, err := c.GetNoteContent(noteId)
	if err != nil {
		return fmt.Errorf("failed to get existing note content: %w", err)
	}

	label, _ := c.GetLabel()
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	// 拼接新内容
	updatedContent := fmt.Sprintf(c.config.AppendSeparator, existingContent, label, timestamp, content)

	if err = c.PutNoteContent(noteId, updatedContent); err != nil {
		return fmt.Errorf("failed to update note content: %w", err)
	}

	c.logger.Info("Upload successful", zap.String("note_id", noteId))
	return nil
}