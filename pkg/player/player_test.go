package player

import (
	"os/exec"
	"testing"
)

func TestCheckFFplayAvailable(t *testing.T) {
	err := CheckFFplayAvailable()

	_, lookErr := exec.LookPath("ffplay")
	if lookErr != nil {
		if err == nil {
			t.Errorf("Expected CheckFFplayAvailable to return error when ffplay is missing")
		}
	} else {
		if err != nil {
			t.Errorf("Expected CheckFFplayAvailable to succeed when ffplay is present, got: %v", err)
		}
	}
}
