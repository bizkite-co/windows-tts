package text

import (
	"reflect"
	"testing"
)

func TestRemoveIncompatibleCharacters(t *testing.T) {
	input := "Hello\x07World\x0bTest\x1fEnd"
	expected := "Hello World Test End"
	result := RemoveIncompatibleCharacters(input)
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestEscapeXML(t *testing.T) {
	input := "Tom & Jerry <movie> \"great\" 'fun'"
	expected := "Tom &amp; Jerry &lt;movie&gt; &#34;great&#34; &#39;fun&#39;"
	result := EscapeXML(input)
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestNormalizeMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Headers and Emphasis",
			input:    "# Header Title\n\nThis is **bold** and *italic* text.",
			expected: "Header Title\n\nThis is bold and italic text.",
		},
		{
			name:     "Markdown Hyperlink",
			input:    "Check out [Go Website](https://go.dev) for details.",
			expected: "Check out Go Website for details.",
		},
		{
			name:     "Inline Code and Fenced Block",
			input:    "Run `go test` inside ```go\npackage main\n``` code block.",
			expected: "Run go test inside \npackage main\n code block.",
		},
		{
			name:     "Lists and Blockquotes",
			input:    "> This is a quote.\n* Item 1\n- Item 2\n1. Item 3",
			expected: "This is a quote.\nItem 1\nItem 2\nItem 3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := NormalizeMarkdown(tt.input)
			if res != tt.expected {
				t.Errorf("NormalizeMarkdown(%q) = %q; want %q", tt.input, res, tt.expected)
			}
		})
	}
}

func TestSplitSentences(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Single sentence",
			input:    "Hello world.",
			expected: []string{"Hello world."},
		},
		{
			name:     "Multiple sentences with markdown headers",
			input:    "# Title\nThis is sentence one. ## Section\nThis is sentence two!",
			expected: []string{"Title", "This is sentence one.", "Section", "This is sentence two!"},
		},
		{
			name:     "No punctuation",
			input:    "Text without trailing punctuation",
			expected: []string{"Text without trailing punctuation"},
		},
		{
			name:     "Empty input",
			input:    "   ",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SplitSentences(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("SplitSentences(%q) = %v; want %v", tt.input, result, tt.expected)
			}
		})
	}
}
