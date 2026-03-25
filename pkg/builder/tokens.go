package builder

import (
	"strings"
	"unicode"
)

// EstimateTokens provides a rough estimate of token count
// Based on the approximation that 1 token ≈ 4 characters for English text
func EstimateTokens(text string) int {
	// Remove extra whitespace
	text = strings.TrimSpace(text)

	// Count words (more accurate for code)
	words := 0
	inWord := false

	for _, r := range text {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			if inWord {
				words++
				inWord = false
			}
		} else {
			inWord = true
		}
	}

	if inWord {
		words++
	}

	// Estimate: ~1.3 tokens per word (accounts for punctuation and code)
	tokens := int(float64(words) * 1.3)

	return tokens
}
