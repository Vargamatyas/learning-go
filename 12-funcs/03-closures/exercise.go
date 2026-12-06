package closures

import "errors"

// DO NOT REMOVE THIS COMMENT
//
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate
func proxy(limit int, call func() int) func() (int, error) {
	return func() (int, error) {
		if limit <= 0 {
			return 0, errors.New("call limit reached")
		}
		limit--
		return call(), nil
	}
}
