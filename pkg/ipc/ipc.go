package ipc

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var portFilePath string

func init() {
	baseDir, err := os.UserCacheDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		baseDir = filepath.Join(home, ".cache")
	}
	appDataDir := filepath.Join(baseDir, "windows-tts")
	_ = os.MkdirAll(appDataDir, 0755)
	portFilePath = filepath.Join(appDataDir, "ipc.port")
}

// StartServer starts a local TCP listener on 127.0.0.1 and writes the active port to ipc.port.
func StartServer(cmdChan chan<- string) (net.Listener, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		listener.Close()
		return nil, err
	}

	err = os.WriteFile(portFilePath, []byte(port), 0644)
	if err != nil {
		listener.Close()
		return nil, err
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
				reader := bufio.NewReader(c)
				line, err := reader.ReadString('\n')
				if err == nil {
					cmd := strings.TrimSpace(line)
					if cmd != "" {
						select {
						case cmdChan <- cmd:
						default:
						}
					}
				}
			}(conn)
		}
	}()

	return listener, nil
}

// SendCommand connects to the active IPC server and sends a command string.
func SendCommand(cmd string) error {
	data, err := os.ReadFile(portFilePath)
	if err != nil {
		return fmt.Errorf("no active TTS session running: %w", err)
	}

	port := strings.TrimSpace(string(data))
	conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 500*time.Millisecond)
	if err != nil {
		_ = os.Remove(portFilePath)
		return fmt.Errorf("failed to connect to running TTS session: %w", err)
	}
	defer conn.Close()

	_, err = fmt.Fprintf(conn, "%s\n", strings.TrimSpace(cmd))
	return err
}

// Cleanup removes the ipc.port file.
func Cleanup() {
	_ = os.Remove(portFilePath)
}
