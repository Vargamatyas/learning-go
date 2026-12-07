package functional

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// INSERT YOUR CODE HERE
func reduce[E, R any](values []E, initial R, combine func(R, E) R) R {
	result := initial
	for _, value := range values {
		result = combine(result, value)
	}
	return result
}
