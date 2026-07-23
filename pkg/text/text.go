package text

import (
	"html"
	"regexp"
	"strings"
	"unicode"
)

var (
	reHeader         = regexp.MustCompile(`(?m)(?:^|\s)#{1,6}\s+`)
	reImageLink      = regexp.MustCompile(`!\[([^\]]*)\]\([^\)]+\)`)
	reInlineLink     = regexp.MustCompile(`\[([^\]]+)\]\([^\)]+\)`)
	reCodeBlockDelim = regexp.MustCompile("```[a-zA-Z0-9]*")
	reInlineCode     = regexp.MustCompile("`([^`]+)`")
	reEmphasis       = regexp.MustCompile(`(\*\*|__|\*|_|~~)`)
	reListBullet     = regexp.MustCompile(`(?m)^[\s]*[\*\-\+]\s+`)
	reNumberedList   = regexp.MustCompile(`(?m)^[\s]*\d+\.\s+`)
	reBlockquote     = regexp.MustCompile(`(?m)^[\s]*>\s+`)
	reHRule          = regexp.MustCompile(`(?m)^[\s]*[\*\-\=_]{3,}[\s]*$`)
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

// NormalizeMarkdown strips Markdown syntax symbols (hashes, links, backticks, bullets)
// so the text reads naturally in human speech.
func NormalizeMarkdown(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}

	// 1. Remove horizontal rules
	s = reHRule.ReplaceAllString(s, "")

	// 2. Remove headers leading hashes (# Header -> Header)
	s = reHeader.ReplaceAllString(s, " ")

	// 3. Remove blockquotes leading '>'
	s = reBlockquote.ReplaceAllString(s, "")

	// 4. Remove list bullet markers (* item, - item, 1. item -> item)
	s = reListBullet.ReplaceAllString(s, "")
	s = reNumberedList.ReplaceAllString(s, "")

	// 5. Clean Markdown image links ![alt](url) -> alt
	s = reImageLink.ReplaceAllString(s, "$1")

	// 6. Clean Markdown hyperlinks [text](url) -> text
	s = reInlineLink.ReplaceAllString(s, "$1")

	// 7. Clean code block fences (```go -> "")
	s = reCodeBlockDelim.ReplaceAllString(s, "")

	// 8. Clean inline backticks `code` -> code
	s = reInlineCode.ReplaceAllString(s, "$1")

	// 9. Remove emphasis formatting (*bold*, **bold**, _italic_, ~~strike~~)
	s = reEmphasis.ReplaceAllString(s, "")

	return strings.TrimSpace(s)
}

// SplitSentences splits text into sentences based on punctuation (. ! ?) and line breaks.
func SplitSentences(s string) []string {
	s = NormalizeMarkdown(s)
	cleaned := strings.TrimSpace(s)
	if cleaned == "" {
		return nil
	}

	var sentences []string

	lines := strings.Split(cleaned, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var current strings.Builder
		runes := []rune(line)
		n := len(runes)

		for i := 0; i < n; i++ {
			r := runes[i]
			current.WriteRune(r)

			if r == '.' || r == '!' || r == '?' {
				if i+1 == n || unicode.IsSpace(runes[i+1]) {
					str := strings.TrimSpace(current.String())
					if str != "" {
						sentences = append(sentences, str)
					}
					current.Reset()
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
	}

	return sentences
}
