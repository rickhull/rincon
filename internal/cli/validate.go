package cli

import "unicode"

// IsWord checks whether s is a valid "word" identifier: starts with a letter or
// underscore, followed by letters, digits, underscores, or dashes.
func IsWord(s string) bool {
	if len(s) == 0 {
		return false
	}
	r := rune(s[0])
	if !unicode.IsLetter(r) && r != '_' {
		return false
	}
	for _, r = range s[1:] {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}
	return true
}
