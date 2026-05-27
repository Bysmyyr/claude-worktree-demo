package stringutils

import (
	"errors"
	"strings"
)

// Truncate shortens s to at most n runes, appending "..." if truncation happened.
// The total length of the returned string must not exceed n.
func Truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	// BUG: this returns n+3 runes total instead of n.
	return string(runes[:n]) + "..."
}

// CountWords returns the number of whitespace-separated words in s.
func CountWords(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	return len(strings.Fields(s))
}

// Repeat returns s concatenated n times. Returns an error if n is negative.
func Repeat(s string, n int) (string, error) {
	if n < 0 {
		return "", errors.New("n must be non-negative")
	}
	return strings.Repeat(s, n), nil
}
