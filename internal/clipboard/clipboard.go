package clipboard

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"trilium-clipboard/internal/logger"
	"go.uber.org/zap"
)

// GetClipboard 获取当前操作系统的剪贴板内容
// 支持 Windows (PowerShell), macOS (pbpaste), Linux (xclip)
func GetClipboard(l *logger.Logger) (string, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// 使用 chcp 65001 设置代码页为 UTF-8 来解决中文乱码问题
		cmd = exec.Command("powershell", "-Command", "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Clipboard")
	case "darwin":
		cmd = exec.Command("pbpaste")
	case "linux":
		cmd = exec.Command("xclip", "-selection", "clipboard", "-o")
	default:
		err := fmt.Errorf("unsupported platform: %s", runtime.GOOS)
		l.Error("Unsupported platform", zap.String("os", runtime.GOOS))
		return "", err
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr // 输出错误到标准错误

	// 设置输出编码为 UTF-8
	if runtime.GOOS == "windows" {
		cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	}

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to execute clipboard command: %w", err)
	}

	content := strings.TrimSpace(out.String())
	if content == "" {
		return "", nil // 空内容不是错误，只是跳过
	}

	l.Debug("Clipboard content retrieved", zap.String("content", l.Truncate(content, 100)))
	return content, nil
}