package testimony

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func StrStrMatch(t *testing.T) {
	assert.Equal(t, 3, strstr("say go, go", " go"))
}

func StrStrNoMatch(t *testing.T) {
	assert.Equal(t, -1, strstr("hello", "Go"))
}

func StrStrEmptySubString(t *testing.T) {
	assert.Equal(t, 0, strstr("abc", ""))
}
