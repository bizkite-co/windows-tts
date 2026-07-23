package updater

import (
	"testing"
)

func TestGitHubReleaseURL(t *testing.T) {
	if GitHubReleaseURL == "" {
		t.Errorf("GitHubReleaseURL must not be empty")
	}
}
