package cli

import (
  "unicode"
  "unicode/utf8"
)

// IsWord checks whether s is a valid "word" identifier: starts with a letter or
// underscore, followed by letters, digits, underscores, or dashes.
func IsWord(s string) bool {
  if len(s) == 0 {
    return false
  }
  r, size := utf8.DecodeRuneInString(s)
  if !unicode.IsLetter(r) && r != '_' {
    return false
  }
  for _, r = range s[size:] {
    if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
      return false
    }
  }
  return true
}
