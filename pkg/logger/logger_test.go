package logger

import (
	"os"
	"strings"
	"testing"
)

func TestLoggerWritesToFile(t *testing.T) {
	logFile := LogFilePath()

	testMsg := "Unit test log entry 12345"
	Log("%s", testMsg)

	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !strings.Contains(string(content), testMsg) {
		t.Errorf("Expected log file to contain %q, log content: %s", testMsg, string(content))
	}
}
