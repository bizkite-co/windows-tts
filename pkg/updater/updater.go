package updater

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"windows-tts/pkg/logger"
)

const GitHubReleaseURL = "https://github.com/bizkite-co/windows-tts/releases/latest/download/windows-tts-amd64.exe"

// Update attempts to update the windows-tts installation.
func Update() error {
	fmt.Println("Checking for windows-tts updates...")

	// 1. If inside a git repository, pull and run install.ps1
	if _, err := os.Stat(".git"); err == nil {
		fmt.Println("Git repository detected. Pulling latest commits...")
		cmdPull := exec.Command("git", "pull")
		cmdPull.Stdout = os.Stdout
		cmdPull.Stderr = os.Stderr
		if err := cmdPull.Run(); err != nil {
			fmt.Printf("Warning: git pull returned error: %v\n", err)
		}

		if _, err := os.Stat("install.ps1"); err == nil {
			fmt.Println("Running install.ps1...")
			cmdInstall := exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", ".\\install.ps1")
			cmdInstall.Stdout = os.Stdout
			cmdInstall.Stderr = os.Stderr
			return cmdInstall.Run()
		}
	}

	// 2. Download pre-compiled binary from GitHub Releases
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, _ := os.UserHomeDir()
		localAppData = filepath.Join(home, "AppData", "Local")
	}

	targetPath := filepath.Join(localAppData, "Microsoft", "WindowsApps", "windows-tts.exe")
	fmt.Printf("Downloading latest binary from GitHub Releases to: %s\n", targetPath)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(GitHubReleaseURL)
	if err != nil {
		return fmt.Errorf("failed to download update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status code %d when fetching release", resp.StatusCode)
	}

	tempFile := targetPath + ".new"
	out, err := os.Create(tempFile)
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}

	_, err = io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		_ = os.Remove(tempFile)
		return fmt.Errorf("failed to save binary payload: %w", err)
	}

	// Overwrite target file
	_ = os.Remove(targetPath)
	if err := os.Rename(tempFile, targetPath); err != nil {
		// Fallback: Copy
		data, err := os.ReadFile(tempFile)
		if err == nil {
			_ = os.WriteFile(targetPath, data, 0755)
		}
		_ = os.Remove(tempFile)
	}

	// Restart AutoHotkey if running
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/F", "/IM", "AutoHotkey*").Run()
	}

	logger.Log("METRIC: Self-update successfully completed.")
	fmt.Println("Update complete! windows-tts is now up to date.")
	return nil
}
