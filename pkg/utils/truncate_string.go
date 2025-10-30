package utils

import (
	"regexp"
	"strings"
)

var MAX_SUMMARY_CHARS = 250

// TruncateAtSentence truncates text at or about maxChars while respecting sentence boundaries.
//
// Attempts to truncate at the last complete sentence before maxChars.
// If no sentence boundary is found before maxChars, truncates at maxChars.
func TruncateAtSentence(text string, maxChars int) string {
	if text == "" || len(text) <= maxChars {
		return text
	}

	// Find all sentence boundaries (., !, ?) up to maxChars
	truncated := text[:maxChars]

	// Look for sentence boundaries: period, exclamation, or question mark followed by space or end
	sentencePattern := regexp.MustCompile(`[.!?](?:\s|$)`)
	matches := sentencePattern.FindAllStringIndex(truncated, -1)

	if len(matches) > 0 {
		// Truncate at the last sentence boundary found
		lastMatch := matches[len(matches)-1]
		return strings.TrimSpace(text[:lastMatch[1]])
	}

	// No sentence boundary found, truncate at maxChars
	return strings.TrimSpace(truncated)
}
