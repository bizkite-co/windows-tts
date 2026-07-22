package ipc

import (
	"testing"
	"time"
)

func TestIPCServerAndCommand(t *testing.T) {
	cmdChan := make(chan string, 10)
	listener, err := StartServer(cmdChan)
	if err != nil {
		t.Fatalf("Failed to start IPC server: %v", err)
	}
	defer func() {
		_ = listener.Close()
		Cleanup()
	}()

	// Send command
	err = SendCommand("prev")
	if err != nil {
		t.Fatalf("Failed to send IPC command: %v", err)
	}

	select {
	case cmd := <-cmdChan:
		if cmd != "prev" {
			t.Errorf("Expected 'prev', got %q", cmd)
		}
	case <-time.After(2 * time.Second):
		t.Errorf("Timed out waiting for IPC command")
	}
}
