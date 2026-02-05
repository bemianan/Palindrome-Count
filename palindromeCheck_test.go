package main

import (
	"strings"
	"testing"
	"unicode"
)

func IsPalindrome(word string) bool {
	cleanWord := strings.Map(func(r rune) rune { // trims off spaces and punctuation marks, and lowers the case
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, strings.ToLower(word))
	letters := strings.Split(cleanWord, "") // change the string to slice to access each letter to reverse their order
	var b strings.Builder
	for i := len(letters) - 1; i >= 0; i-- {
		b.WriteString(letters[i])
	}
	newWord := b.String()
	if newWord == cleanWord {
		return true
	}
	return false
}
func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		word     string
		expected bool
	}{
		{
			word:     "level",
			expected: true,
		},
		{
			word:     "Never odd or even.",
			expected: true,
		},
		{
			word:     "Yo, banana boy",
			expected: true,
		},
		{
			word:     "Madam!",
			expected: true,
		},
		{
			word:     "hellooo",
			expected: false,
		},
	}
	for _, indv_test := range tests {
		actual := IsPalindrome(indv_test.word)
		if actual != indv_test.expected {
			t.Errorf("Test %s, failed. expected %t, got %t", indv_test.word, indv_test.expected, actual)
		}

	}

}
