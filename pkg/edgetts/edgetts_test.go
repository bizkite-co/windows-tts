package edgetts

import (
	"regexp"
	"strings"
	"testing"
)

func TestGenerateSecMSGECFormat(t *testing.T) {
	gec := generateSecMSGEC()
	if len(gec) != 64 {
		t.Errorf("Expected 64 hex characters SHA256 string, got len %d (%s)", len(gec), gec)
	}

	matched, err := regexp.MatchString(`^[0-9A-F]{64}$`, gec)
	if err != nil || !matched {
		t.Errorf("Expected uppercase hex string of length 64, got %s", gec)
	}
}

func TestDateToStringFormat(t *testing.T) {
	dateStr := dateToString()
	if !strings.Contains(dateStr, "GMT+0000 (Coordinated Universal Time)") {
		t.Errorf("Unexpected date format: %s", dateStr)
	}
}

func TestMakeSSMLStructure(t *testing.T) {
	voice := "en-US-AndrewNeural"
	escapedText := "Hello &amp; welcome"
	ssml := makeSSML(voice, escapedText)

	if !strings.Contains(ssml, "<voice name='en-US-AndrewNeural'>") {
		t.Errorf("SSML missing voice tag: %s", ssml)
	}
	if !strings.Contains(ssml, escapedText) {
		t.Errorf("SSML missing text payload: %s", ssml)
	}
	if !strings.Contains(ssml, "</speak>") {
		t.Errorf("SSML missing closing speak tag: %s", ssml)
	}
}
