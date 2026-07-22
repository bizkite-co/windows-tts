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
			name:     "Multiple sentences with spaces",
			input:    "This is sentence one. This is sentence two! Is this sentence three?",
			expected: []string{"This is sentence one.", "This is sentence two!", "Is this sentence three?"},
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
