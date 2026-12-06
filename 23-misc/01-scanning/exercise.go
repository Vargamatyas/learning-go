package scanning

import (
	"bufio"
	"io"
	"unicode"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// counter reads a text and returns the counted values.
func counter(reader io.Reader) int {
	input := bufio.NewReader(reader)
	count := 0
	for {
		char, _, err := input.ReadRune()
		if err != nil {
			return count
		}
		if unicode.IsUpper(char) {
			count++
		}
	}
}
