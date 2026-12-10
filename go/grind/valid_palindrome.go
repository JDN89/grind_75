package grind

import (
	"strings"
	"unicode"
)

func IsPalindrome(s string) bool {
	return isPalindrome(s)
}

func isPalindrome(s string) bool {
	var clean strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			clean.WriteRune(r)
		}
	}

	runes := []rune(clean.String())
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}
	return true
}
