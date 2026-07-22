package text

import (
	"html"
	"strings"
	"unicode"
)

// RemoveIncompatibleCharacters replaces control characters unsupported by Edge TTS with spaces.
func RemoveIncompatibleCharacters(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if (r >= 0 && r <= 8) || (r >= 11 && r <= 12) || (r >= 14 && r <= 31) {
			sb.WriteRune(' ')
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// EscapeXML escapes text for inclusion in SSML XML payload.
func EscapeXML(s string) string {
	return html.EscapeString(s)
}

// SplitSentences splits text into sentences based on punctuation sentence endings (. ! ?).
func SplitSentences(s string) []string {
	cleaned := strings.TrimSpace(s)
	if cleaned == "" {
		return nil
	}

	var sentences []string
	var current strings.Builder

	runes := []rune(cleaned)
	n := len(runes)

	for i := 0; i < n; i++ {
		r := runes[i]
		current.WriteRune(r)

		// Check if r is a sentence terminal punctuation
		if r == '.' || r == '!' || r == '?' {
			// Check if next char is whitespace or end of string
			if i+1 == n || unicode.IsSpace(runes[i+1]) {
				str := strings.TrimSpace(current.String())
				if str != "" {
					sentences = append(sentences, str)
				}
				current.Reset()
				// Skip consecutive whitespace
				for i+1 < n && unicode.IsSpace(runes[i+1]) {
					i++
				}
			}
		}
	}

	if current.Len() > 0 {
		str := strings.TrimSpace(current.String())
		if str != "" {
			sentences = append(sentences, str)
		}
	}

	if len(sentences) == 0 && cleaned != "" {
		return []string{cleaned}
	}

	return sentences
}
