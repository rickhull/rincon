package cli

import "testing"

func TestIsWordValid(t *testing.T) {
  cases := []string{"word", "_private", "my-var", "camelCase", "A", "a1", "_"}
  for _, s := range cases {
    if !IsWord(s) {
      t.Errorf("IsWord(%q) should be true", s)
    }
  }
}

func TestIsWordInvalid(t *testing.T) {
  cases := []string{"", "1start", "has space", "dot.s", "slash/b", "a*b", "a+b"}
  for _, s := range cases {
    if IsWord(s) {
      t.Errorf("IsWord(%q) should be false", s)
    }
  }
}
