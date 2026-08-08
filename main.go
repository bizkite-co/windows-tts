package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"windows-tts/pkg/cache"
	"windows-tts/pkg/edgetts"
	"windows-tts/pkg/ipc"
	"windows-tts/pkg/logger"
	"windows-tts/pkg/player"
	"windows-tts/pkg/text"
	"windows-tts/pkg/updater"
)

type SentenceStream struct {
	Index    int
	Sentence string
	mu       sync.Mutex
	chunks   [][]byte
	sub      chan []byte
	done     chan struct{}
	err      error
}

func NewSentenceStream(idx int, sentence string) *SentenceStream {
	return &SentenceStream{
		Index:    idx,
		Sentence: sentence,
		done:     make(chan struct{}),
	}
}

func (s *SentenceStream) PushChunk(chunk []byte) {
	s.mu.Lock()
	cp := make([]byte, len(chunk))
	copy(cp, chunk)
	s.chunks = append(s.chunks, cp)
	sub := s.sub
	s.mu.Unlock()

	if sub != nil {
		select {
		case sub <- cp:
		default:
		}
	}
}

func (s *SentenceStream) Finish(err error) {
	s.mu.Lock()
	s.err = err
	sub := s.sub
	s.mu.Unlock()

	if sub != nil {
		close(sub)
	}
	close(s.done)
}

func (s *SentenceStream) Play(ctx context.Context, stdin io.Writer, cacheFile *os.File, onFirstChunk func()) error {
	s.mu.Lock()
	sub := make(chan []byte, 128)
	s.sub = sub
	existingChunks := make([][]byte, len(s.chunks))
	copy(existingChunks, s.chunks)
	isDone := false
	select {
	case <-s.done:
		isDone = true
	default:
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.sub = nil
		s.mu.Unlock()
	}()

	// 1. Play already downloaded chunks
	for _, chunk := range existingChunks {
		if cacheFile != nil {
			_, _ = cacheFile.Write(chunk)
		}
		if onFirstChunk != nil {
			onFirstChunk()
		}
		if _, err := stdin.Write(chunk); err != nil {
			return err
		}
	}

	if isDone {
		return nil
	}

	// 2. Stream remaining live chunks as they arrive from WebSocket
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case chunk, ok := <-sub:
			if !ok {
				return nil
			}
			if cacheFile != nil {
				_, _ = cacheFile.Write(chunk)
			}
			if onFirstChunk != nil {
				onFirstChunk()
			}
			if _, err := stdin.Write(chunk); err != nil {
				return err
			}
		}
	}
}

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
		case "--update", "-update", "-u":
			if err := updater.Update(); err != nil {
				fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
				os.Exit(1)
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
		fmt.Println("  windows-tts --update       (update to latest release)")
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
		if err := player.PlayCachedFile(sessionCtx, cachePath); err != nil && sessionCtx.Err() == nil {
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

	logger.Log("METRIC: Cache MISS | Length: %d chars | Hash: %s | Split into %d sentences | Parallel Pre-fetch Streaming...",
		textLen, textHash, len(sentences))

	cacheFile, _ := os.Create(cachePath)
	defer func() {
		if cacheFile != nil {
			_ = cacheFile.Close()
		}
	}()

	// Prepare sentence streams
	streams := make([]*SentenceStream, len(sentences))
	for idx, s := range sentences {
		streams[idx] = NewSentenceStream(idx, s)
	}

	// Downloader pool: up to 4 concurrent WebSocket downloads
	go func() {
		sem := make(chan struct{}, 4)
		for _, st := range streams {
			select {
			case <-sessionCtx.Done():
				return
			default:
			}

			sem <- struct{}{}
			go func(s *SentenceStream) {
				defer func() { <-sem }()

				outChan := make(chan []byte, 64)
				go func() {
					defer close(outChan)
					err := edgetts.StreamSentence(sessionCtx, s.Sentence, voice, outChan)
					if err != nil && sessionCtx.Err() == nil {
						logger.Log("METRIC: Downloader error for sentence %d: %v", s.Index, err)
					}
				}()

				for chunk := range outChan {
					s.PushChunk(chunk)
				}
				s.Finish(nil)
			}(st)
		}
	}()

	var firstChunkOnce sync.Once
	var firstChunkTime time.Time
	onFirstChunk := func() {
		firstChunkOnce.Do(func() {
			firstChunkTime = time.Now()
		})
	}

	i := 0
	for i < len(sentences) {
		select {
		case <-sessionCtx.Done():
			logger.Log("METRIC: Playback session canceled.")
			return
		default:
		}

		// -f mp3: stdin has no container probe info; helps flaky essentials builds exit cleanly.
		cmd := exec.CommandContext(sessionCtx, "ffplay", "-nodisp", "-autoexit", "-f", "mp3", "-")
		stdin, err := cmd.StdinPipe()
		if err != nil {
			break
		}
		cmd.Stdout = nil
		cmd.Stderr = nil

		if err := cmd.Start(); err != nil {
			break
		}

		skipRequested := ""
		// Local cancel so the IPC watcher exits after this ffplay session ends.
		// Without this, <-sentenceCmdDone deadlocks after normal playback (sessionCtx
		// stays open) and leaves zombie windows-tts processes.
		ffplayCtx, ffplayCancel := context.WithCancel(sessionCtx)
		sentenceCmdDone := make(chan struct{})

		go func() {
			defer close(sentenceCmdDone)
			for {
				select {
				case <-ffplayCtx.Done():
					return
				case cmdStr := <-cmdChan:
					if cmdStr == "prev" || cmdStr == "next" {
						skipRequested = cmdStr
						_ = stdin.Close()
						return
					} else if cmdStr == "stop" {
						skipRequested = "stop"
						sessionCancel()
						_ = stdin.Close()
						return
					}
				}
			}
		}()

		// Continuous playback loop: feed sentences sequentially into active ffplay stdin
		for i < len(sentences) {
			st := streams[i]

			playErr := st.Play(sessionCtx, stdin, cacheFile, onFirstChunk)
			if playErr != nil || skipRequested != "" || sessionCtx.Err() != nil {
				break
			}

			// Sentence finished playing seamlessly -> advance to next sentence in same ffplay process
			i++
		}

		_ = stdin.Close()
		ffplayCancel()
		_ = cmd.Wait()
		<-sentenceCmdDone

		if skipRequested == "prev" {
			logger.Log("METRIC: Navigation: Previous Sentence")
			if i > 0 {
				i--
			}
		} else if skipRequested == "next" {
			logger.Log("METRIC: Navigation: Next Sentence")
			if i < len(sentences)-1 {
				i++
			}
		} else if skipRequested == "stop" || sessionCtx.Err() != nil {
			break
		} else if i >= len(sentences) {
			// Finished all sentences normally
			break
		}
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
