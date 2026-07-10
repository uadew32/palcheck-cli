package main

import (
	"strings"
	"unicode"
)

// Normalize strips punctuation and spacing, then lowercases the remaining
// letters and digits. It is exported for tests and future command modes.
func Normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// IsPalindrome reports whether s reads the same forwards and backwards after
// normalization.
func IsPalindrome(s string) bool {
	runes := []rune(Normalize(s))
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
