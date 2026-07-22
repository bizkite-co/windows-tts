package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"windows-tts/pkg/cache"
	"windows-tts/pkg/edgetts"
	"windows-tts/pkg/logger"
	"windows-tts/pkg/player"
	"windows-tts/pkg/text"
)

func readInputText() (string, error) {
	// If a positional argument is provided and is not "-", read it as file path or literal text
	if len(os.Args) >= 2 && os.Args[1] != "-" {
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

	// Check if stdin is piped or explicitly specified via "-"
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
	// 1. Check if player prerequisites are met
	if err := player.CheckFFplayAvailable(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: ffplay is required for audio playback but was not found in your system PATH.\n")
		fmt.Fprintf(os.Stderr, "Please install ffmpeg (e.g. 'scoop install ffmpeg' or 'winget install ffmpeg').\n")
		logger.Log("ERROR: ffplay executable missing from PATH.")
		os.Exit(1)
	}

	// 2. Read input text from arg, file, or stdin pipe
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
		fmt.Println("  cat file.txt | windows-tts (reads piped stdin)")
		return
	}

	startTime := time.Now()
	textLen := len(textToRead)
	cachePath, textHash := cache.GetCachePath(textToRead)
	voice := edgetts.DefaultVoice

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 3. Check if it's already in the cache
	if cache.IsCached(cachePath) {
		logger.Log("METRIC: Cache HIT | Length: %d chars | Hash: %s", textLen, textHash)
		playStart := time.Now()
		if err := player.PlayCachedFile(ctx, cachePath); err != nil {
			logger.Log("METRIC: Playback error: %v", err)
		}
		playEnd := time.Now()
		logger.Log("METRIC: Playback Finished (Cached) | Total Time: %.3fs | Playback Time: %.3fs",
			playEnd.Sub(startTime).Seconds(), playEnd.Sub(playStart).Seconds())
		return
	}

	// 4. Cache MISS: Split into sentences and stream
	sentences := text.SplitSentences(textToRead)
	if len(sentences) == 0 {
		return
	}

	logger.Log("METRIC: Cache MISS | Length: %d chars | Hash: %s | Split into %d sentences | Streaming TTS...",
		textLen, textHash, len(sentences))

	cacheFile, err := os.Create(cachePath)
	if err != nil {
		logger.Log("METRIC: Error creating cache file: %v", err)
	}

	chunkChan := make(chan []byte, 64)

	// Start streaming TTS in background goroutine
	go func() {
		_ = edgetts.StreamText(ctx, sentences, voice, chunkChan)
	}()

	firstChunkTime, playErr := player.PlayStream(ctx, chunkChan, cacheFile)
	if cacheFile != nil {
		_ = cacheFile.Close()
	}

	if playErr != nil && !errors.Is(playErr, player.ErrFFplayNotFound) {
		logger.Log("METRIC: Playback error or interruption: %v", playErr)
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
