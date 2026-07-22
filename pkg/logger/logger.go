package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	mu            sync.Mutex
	userConfigDir string
	logFilePath   string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	userConfigDir = filepath.Join(home, ".config", "windows-tts")
	_ = os.MkdirAll(userConfigDir, 0755)
	logFilePath = filepath.Join(userConfigDir, "debug.log")
}

// Log writes a timestamped message to the debug log with log rotation.
func Log(format string, v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()

	msg := fmt.Sprintf(format, v...)
	timestamp := time.Now().Format("2006-01-02 15:04:05.000000")
	line := fmt.Sprintf("%s: %s\n", timestamp, msg)

	// Log rotation: If file > 1MB, clear it
	if info, err := os.Stat(logFilePath); err == nil && info.Size() > 1024*1024 {
		_ = os.WriteFile(logFilePath, []byte(fmt.Sprintf("--- Log Rotated at %s ---\n", timestamp)), 0644)
	}

	f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	_, _ = f.WriteString(line)
}

// LogFilePath returns the location of the log file.
func LogFilePath() string {
	return logFilePath
}
