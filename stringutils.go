package stringutils

import (
	"errors"
	"strings"
)

// Throw panics with err, to be recovered by Try. No-ops on nil.
func Throw(err error) {
	if err == nil {
		return
	}
	panic(err)
}

// Truncate shortens s to at most n runes, appending "..." if truncation happened.
// The total length of the returned string must not exceed n.
func Truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-3]) + "..."
}

// CountWords returns the number of whitespace-separated words in s.
func CountWords(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	return len(strings.Fields(s))
}

// Repeat returns s concatenated n times. Panics if n is negative.
func Repeat(s string, n int) string {
	if n < 0 {
		Throw(errors.New("n must be non-negative"))
	}
	return strings.Repeat(s, n)
}
