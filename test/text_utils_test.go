package test

import (
	"testing"

	"github.com/soundprediction/go-graphiti/pkg/utils"
)

// TestHelloEmpty calls greetings.Hello with an empty string,
// checking for an error.
func TestTruncateAtShortText(t *testing.T) {
	///Test that short text is returned unchanged

	var text = "This is a short sentence."
	var result = utils.TruncateAtSentence(text, 100)

	if text != result {
		t.Errorf(`result = %s, want %s, error`, result, text)
	}
}

func TestTruncateAtEmpty(t *testing.T) {
	///Test that short text is returned unchanged

	var text = ""
	var result = utils.TruncateAtSentence(text, 100)

	if text != result {
		t.Errorf(`result = %s, want %s, error`, result, text)
	}
}

func TestTruncateAtSentenceExactLength(t *testing.T) {
	///Test text at exactly max_chars."""

	var text = ""
	for range 100 {
		text += "A"
	}
	var result = utils.TruncateAtSentence(text, 100)
	if text != result {
		t.Errorf(`result = %s, want %s, error`, result, text)
	}
}

func TestTruncateAtSentenceWithPeriod(t *testing.T) {
	//"""Test truncation at sentence boundary with period."""
	var text = "First sentence. Second sentence. Third sentence. Fourth sentence."
	var result = utils.TruncateAtSentence(text, 40)

	if result != "First sentence. Second sentence." {
		t.Errorf(`result = %s, want %s, error`, result, "First sentence. Second sentence.")
	}
	if len(result) > 40 {
		t.Errorf(`result = %d, want <=%d, error`, len(result), 40)
	}
}

func TestTruncateAtSentenceWithQuestion(t *testing.T) {
	text := "What is this? This is a test. More text here."
	result := utils.TruncateAtSentence(text, 30)

	if result != "What is this? This is a test." {
		t.Errorf(`result = %s, want %s`, result, "What is this? This is a test.")
	}
	if len(result) > 32 {
		t.Errorf(`result length = %d, want <= 32`, len(result))
	}
}

func TestTruncateAtSentenceWithExclamation(t *testing.T) {
	text := "Hello world! This is exciting. And more text."
	result := utils.TruncateAtSentence(text, 30)

	if result != "Hello world! This is exciting." {
		t.Errorf(`result = %s, want %s`, result, "Hello world! This is exciting.")
	}
	if len(result) > 32 {
		t.Errorf(`result length = %d, want <= 32`, len(result))
	}
}

func TestTruncateAtSentenceNoBoundary(t *testing.T) {
	text := "This is a very long sentence without any punctuation marks near the beginning"
	result := utils.TruncateAtSentence(text, 30)

	if len(result) > 30 {
		t.Errorf(`result length = %d, want <= 30`, len(result))
	}
	if result[:28] != "This is a very long sentence" {
		t.Errorf(`result doesn't start with expected text: %s`, result)
	}
}

func TestTruncateAtSentenceMultiplePeriods(t *testing.T) {
	text := "A. B. C. D. E. F. G. H."
	result := utils.TruncateAtSentence(text, 10)

	if result != "A. B. C." {
		t.Errorf(`result = %s, want %s`, result, "A. B. C.")
	}
	if len(result) > 10 {
		t.Errorf(`result length = %d, want <= 10`, len(result))
	}
}

func TestTruncateAtSentenceStripsTrailingWhitespace(t *testing.T) {
	text := "First sentence.   Second sentence."
	result := utils.TruncateAtSentence(text, 20)

	if result != "First sentence." {
		t.Errorf(`result = %s, want %s`, result, "First sentence.")
	}
	if result[len(result)-1] == ' ' {
		t.Errorf(`result ends with whitespace: %s`, result)
	}
}

func TestMaxSummaryCharsConstant(t *testing.T) {
	if utils.MAX_SUMMARY_CHARS != 250 {
		t.Errorf(`MAX_SUMMARY_CHARS = %d, want 250`, utils.MAX_SUMMARY_CHARS)
	}
}

func TestTruncateAtSentenceRealisticSummary(t *testing.T) {
	text := "John is a software engineer who works at a tech company in San Francisco. " +
		"He has been programming for over 10 years and specializes in Python and distributed systems. " +
		"John enjoys hiking on weekends and is learning to play guitar. " +
		"He graduated from MIT with a degree in computer science."
	result := utils.TruncateAtSentence(text, utils.MAX_SUMMARY_CHARS)

	if len(result) > utils.MAX_SUMMARY_CHARS {
		t.Errorf(`result length = %d, want <= %d`, len(result), utils.MAX_SUMMARY_CHARS)
	}
	if result[len(result)-1] != '.' {
		t.Errorf(`result doesn't end with period: %s`, result)
	}
	if !contains(result, "John is a software engineer") {
		t.Errorf(`result doesn't contain expected text: %s`, result)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
