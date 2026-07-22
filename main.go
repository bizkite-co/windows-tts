package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"windows-tts/pkg/cache"
	"windows-tts/pkg/edgetts"
	"windows-tts/pkg/ipc"
	"windows-tts/pkg/logger"
	"windows-tts/pkg/player"
	"windows-tts/pkg/text"
)

func readInputText() (string, error) {
	if len(os.Args) >= 2 && !strings.HasPrefix(os.Args[1], "-") {
		inputArg := os.Args[1]
		if info, err := os.Stat(inputArg); err == nil && !info.IsDir() {
			data, err := os.ReadFile(inputArg)
			if err != nil {
				return "", fmt.Errorf("error reading file %s: %w", inputArg, err)
			}
			return string(data), nil
		}
		return inputArg, nil
	}

	stat, _ := os.Stdin.Stat()
	isPiped := (stat.Mode() & os.ModeCharDevice) == 0
	if isPiped || (len(os.Args) >= 2 && os.Args[1] == "-") {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("error reading stdin: %w", err)
		}
		return string(data), nil
	}

	return "", nil
}

func main() {
	// Handle CLI navigation commands (--prev, --next, --stop)
	if len(os.Args) >= 2 {
		arg := strings.ToLower(os.Args[1])
		switch arg {
		case "--prev", "-prev", "-p":
			if err := ipc.SendCommand("prev"); err != nil {
				fmt.Fprintf(os.Stderr, "No active session: %v\n", err)
			}
			return
		case "--next", "-next", "-n":
			if err := ipc.SendCommand("next"); err != nil {
				fmt.Fprintf(os.Stderr, "No active session: %v\n", err)
			}
			return
		case "--stop", "-stop", "-s":
			if err := ipc.SendCommand("stop"); err != nil {
				fmt.Fprintf(os.Stderr, "No active session: %v\n", err)
			}
			return
		}
	}

	// 1. Check prerequisites
	if err := player.CheckFFplayAvailable(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: ffplay is required for audio playback but was not found in your system PATH.\n")
		fmt.Fprintf(os.Stderr, "Please install ffmpeg (e.g. 'scoop install ffmpeg' or 'winget install ffmpeg').\n")
		logger.Log("ERROR: ffplay executable missing from PATH.")
		os.Exit(1)
	}

	// 2. Read input text
	textToRead, err := readInputText()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		logger.Log("ERROR: %v", err)
		os.Exit(1)
	}

	textToRead = strings.TrimSpace(textToRead)
	if textToRead == "" {
		fmt.Println("Windows Text-to-Speech (TTS) Reader")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  windows-tts \"text to read\"")
		fmt.Println("  windows-tts <file-path>")
		fmt.Println("  windows-tts -              (reads from stdin)")
		fmt.Println("  windows-tts --prev         (skip back one sentence)")
		fmt.Println("  windows-tts --next         (skip forward one sentence)")
		fmt.Println("  windows-tts --stop         (stop playback)")
		return
	}

	// Stop any existing session before starting a new one
	_ = ipc.SendCommand("stop")

	cmdChan := make(chan string, 10)
	listener, err := ipc.StartServer(cmdChan)
	if err == nil && listener != nil {
		defer func() {
			_ = listener.Close()
			ipc.Cleanup()
		}()
	}

	startTime := time.Now()
	textLen := len(textToRead)
	cachePath, textHash := cache.GetCachePath(textToRead)
	voice := edgetts.DefaultVoice

	sessionCtx, sessionCancel := context.WithCancel(context.Background())
	defer sessionCancel()

	// Global command handler for IPC
	go func() {
		for {
			select {
			case <-sessionCtx.Done():
				return
			case cmd := <-cmdChan:
				if cmd == "stop" {
					logger.Log("METRIC: Stop command received via IPC.")
					sessionCancel()
					return
				}
			}
		}
	}()

	// Check single file cache HIT
	if cache.IsCached(cachePath) {
		logger.Log("METRIC: Cache HIT | Length: %d chars | Hash: %s", textLen, textHash)
		playStart := time.Now()
		if err := player.PlayCachedFile(sessionCtx, cachePath); err != nil && !errors.Is(err, context.Canceled) {
			logger.Log("METRIC: Playback error: %v", err)
		}
		playEnd := time.Now()
		logger.Log("METRIC: Playback Finished (Cached) | Total Time: %.3fs | Playback Time: %.3fs",
			playEnd.Sub(startTime).Seconds(), playEnd.Sub(playStart).Seconds())
		return
	}

	sentences := text.SplitSentences(textToRead)
	if len(sentences) == 0 {
		return
	}

	logger.Log("METRIC: Cache MISS | Length: %d chars | Hash: %s | Split into %d sentences | Streaming TTS...",
		textLen, textHash, len(sentences))

	cacheFile, _ := os.Create(cachePath)
	defer func() {
		if cacheFile != nil {
			_ = cacheFile.Close()
		}
	}()

	var firstChunkOnce sync.Once
	var firstChunkTime time.Time

	i := 0
	for i < len(sentences) {
		select {
		case <-sessionCtx.Done():
			logger.Log("METRIC: Playback session canceled.")
			return
		default:
		}

		currentSentence := sentences[i]
		sentenceCtx, sentenceCancel := context.WithCancel(sessionCtx)

		// Drain command channel or handle prev/next for current sentence
		skipRequested := ""

		sentenceCmdHandlerDone := make(chan struct{})
		go func() {
			defer close(sentenceCmdHandlerDone)
			for {
				select {
				case <-sentenceCtx.Done():
					return
				case cmd := <-cmdChan:
					if cmd == "prev" || cmd == "next" {
						skipRequested = cmd
						sentenceCancel()
						return
					} else if cmd == "stop" {
						skipRequested = "stop"
						sessionCancel()
						sentenceCancel()
						return
					}
				}
			}
		}()

		chunkChan := make(chan []byte, 64)
		go func() {
			_ = edgetts.StreamText(sentenceCtx, []string{currentSentence}, voice, chunkChan)
		}()

		fTime, playErr := player.PlayStream(sentenceCtx, chunkChan, cacheFile)
		sentenceCancel()
		<-sentenceCmdHandlerDone

		if !fTime.IsZero() {
			firstChunkOnce.Do(func() {
				firstChunkTime = fTime
			})
		}

		if playErr != nil && errors.Is(sessionCtx.Err(), context.Canceled) {
			break
		}

		if skipRequested == "prev" {
			logger.Log("METRIC: Navigation: Previous Sentence (sentence %d -> %d)", i+1, max(1, i))
			if i > 0 {
				i--
			}
			continue
		} else if skipRequested == "next" {
			logger.Log("METRIC: Navigation: Next Sentence (sentence %d -> %d)", i+1, i+2)
			i++
			continue
		} else if skipRequested == "stop" {
			break
		}

		i++
	}

	if !firstChunkTime.IsZero() {
		latency := firstChunkTime.Sub(startTime).Seconds()
		logger.Log("METRIC: First Audio Chunk Received | Latency: %.3fs (Sentence 1)", latency)
	}

	streamEndTime := time.Now()
	logger.Log("METRIC: Streaming Finished | Duration: %.3fs", streamEndTime.Sub(startTime).Seconds())

	playEndTime := time.Now()
	playbackDuration := playEndTime.Sub(startTime).Seconds()
	if !firstChunkTime.IsZero() {
		playbackDuration = playEndTime.Sub(firstChunkTime).Seconds()
	}

	logger.Log("METRIC: Playback Finished | Total Time: %.3fs | Playback Duration: %.3fs",
		playEndTime.Sub(startTime).Seconds(), playbackDuration)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
