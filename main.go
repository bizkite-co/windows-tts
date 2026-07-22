package main

import (
	"context"
	"os"
	"strings"
	"time"

	"windows-tts/pkg/cache"
	"windows-tts/pkg/edgetts"
	"windows-tts/pkg/logger"
	"windows-tts/pkg/player"
	"windows-tts/pkg/text"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	inputArg := os.Args[1]
	var textToRead string

	if info, err := os.Stat(inputArg); err == nil && !info.IsDir() {
		data, err := os.ReadFile(inputArg)
		if err != nil {
			logger.Log("Error reading file %s: %v", inputArg, err)
			os.Exit(1)
		}
		textToRead = string(data)
	} else {
		textToRead = inputArg
	}

	textToRead = strings.TrimSpace(textToRead)
	if textToRead == "" {
		return
	}

	startTime := time.Now()
	textLen := len(textToRead)
	cachePath, textHash := cache.GetCachePath(textToRead)
	voice := edgetts.DefaultVoice

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Check if it's already in the cache
	if cache.IsCached(cachePath) {
		logger.Log("METRIC: Cache HIT | Length: %d chars | Hash: %s", textLen, textHash)
		playStart := time.Now()
		_ = player.PlayCachedFile(ctx, cachePath)
		playEnd := time.Now()
		logger.Log("METRIC: Playback Finished (Cached) | Total Time: %.3fs | Playback Time: %.3fs",
			playEnd.Sub(startTime).Seconds(), playEnd.Sub(playStart).Seconds())
		return
	}

	// 2. Cache MISS: Split into sentences and stream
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

	if playErr != nil {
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
