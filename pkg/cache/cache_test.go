package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetCachePath(t *testing.T) {
	path1, hash1 := GetCachePath("Hello World")
	path2, hash2 := GetCachePath("Hello World")
	path3, hash3 := GetCachePath("Different Text")

	if hash1 != hash2 {
		t.Errorf("Expected identical hash for identical text, got %s and %s", hash1, hash2)
	}
	if path1 != path2 {
		t.Errorf("Expected identical path for identical text, got %s and %s", path1, path2)
	}
	if hash1 == hash3 {
		t.Errorf("Expected different hashes for different text, got %s", hash1)
	}
	if path1 == path3 {
		t.Errorf("Expected different paths for different text, got %s", path1)
	}
	if filepath.Ext(path1) != ".mp3" {
		t.Errorf("Expected .mp3 extension, got %s", filepath.Ext(path1))
	}
}

func TestCacheExistenceAndCleanup(t *testing.T) {
	sampleText := "Unit test cache passage"
	cachePath, _ := GetCachePath(sampleText)

	// Clean up initially if left over
	Cleanup(cachePath)

	if IsCached(cachePath) {
		t.Errorf("Expected IsCached to be false before file creation")
	}

	// Create temporary non-empty cache file
	err := os.WriteFile(cachePath, []byte("fake mp3 header data"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test cache file: %v", err)
	}

	if !IsCached(cachePath) {
		t.Errorf("Expected IsCached to be true after creating non-empty file")
	}

	// Clean up
	Cleanup(cachePath)

	if IsCached(cachePath) {
		t.Errorf("Expected IsCached to be false after Cleanup")
	}
}
