package search

import (
	"io"
	"strings"
	"unicode"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// search reads a text and a word and returns true if the word appears in the text and false if it does not.
func contain(reader io.Reader, word string) bool {
	text, _ := io.ReadAll(reader)
	words := strings.FieldsFunc(string(text), func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsNumber(char)
	})

	seen := false
	for _, candidate := range words {
		if strings.EqualFold(candidate, word) {
			if seen {
				return true
			}
			seen = true
		}
	}
	return false
}
