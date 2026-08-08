package player

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"windows-tts/pkg/logger"
)

// ErrFFplayNotFound is returned when ffplay executable is missing from system PATH.
var ErrFFplayNotFound = errors.New("ffplay executable not found in PATH")

// CheckFFplayAvailable verifies if ffplay is installed and available in system PATH.
func CheckFFplayAvailable() error {
	_, err := exec.LookPath("ffplay")
	if err != nil {
		return ErrFFplayNotFound
	}
	return nil
}

// PlayCachedFile plays an existing audio file using ffplay.
func PlayCachedFile(ctx context.Context, filePath string) error {
	if err := CheckFFplayAvailable(); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "ffplay", "-nodisp", "-autoexit", filePath)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}

// PlayStream streams chunks from chunkChan into ffplay stdin and writes them to cacheFile.
// Returns the timestamp when the first audio chunk was received.
func PlayStream(ctx context.Context, chunkChan <-chan []byte, cacheFile *os.File) (time.Time, error) {
	if err := CheckFFplayAvailable(); err != nil {
		return time.Time{}, fmt.Errorf("%w", err)
	}

	cmd := exec.CommandContext(ctx, "ffplay", "-nodisp", "-autoexit", "-f", "mp3", "-")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return time.Time{}, err
	}
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return time.Time{}, err
	}

	var firstChunkTime time.Time
	var once sync.Once
	pipeClosedEarly := false

	for chunk := range chunkChan {
		if chunk == nil {
			continue
		}

		once.Do(func() {
			firstChunkTime = time.Now()
		})

		if cacheFile != nil {
			_, _ = cacheFile.Write(chunk)
		}

		if !pipeClosedEarly {
			_, writeErr := stdin.Write(chunk)
			if writeErr != nil {
				if errors.Is(writeErr, io.ErrClosedPipe) || errors.Is(writeErr, syscall.EPIPE) {
					logger.Log("METRIC: ffplay pipe closed early (user probably stopped playback).")
					pipeClosedEarly = true
				} else {
					logger.Log("METRIC: Stdin write error: %v", writeErr)
					pipeClosedEarly = true
				}
			}
		}
	}

	_ = stdin.Close()
	waitErr := cmd.Wait()

	if pipeClosedEarly {
		return firstChunkTime, nil
	}

	return firstChunkTime, waitErr
}
