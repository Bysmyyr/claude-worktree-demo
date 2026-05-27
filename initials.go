package stringutils

import (
	"strings"
	"unicode"
)

// Initials returns the uppercased first letter of each whitespace-separated word in name.
func Initials(name string) string {
	var b strings.Builder
	for _, word := range strings.Fields(name) {
		for _, r := range word {
			b.WriteRune(unicode.ToUpper(r))
			break
		}
	}
	return b.String()
}
