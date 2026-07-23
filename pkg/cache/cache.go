package cache

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
)

var cacheDir string

func init() {
	baseDir, err := os.UserCacheDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		baseDir = filepath.Join(home, ".cache")
	}
	cacheDir = filepath.Join(baseDir, "windows-tts", "audio_cache")
	_ = os.MkdirAll(cacheDir, 0755)
}

// GetCachePath returns the file path for the given text hash and the hash string itself.
func GetCachePath(text string) (string, string) {
	hashBytes := md5.Sum([]byte(text))
	hashStr := hex.EncodeToString(hashBytes[:])
	return filepath.Join(cacheDir, hashStr+".mp3"), hashStr
}

// IsCached returns true if the cached audio file exists and has a non-zero size.
func IsCached(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Size() > 0
}

// Cleanup removes a cache file if it exists.
func Cleanup(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}

// CacheDir returns the path to the cache directory.
func CacheDir() string {
	return cacheDir
}
