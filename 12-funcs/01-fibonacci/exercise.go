package fibonacci

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func fibonacci(n int) int {
	return fibonacciFrom(n, 0, 1)
}

func fibonacciFrom(n, current, next int) int {
	if n <= 0 {
		return current
	}
	return fibonacciFrom(n-1, next, current+next)
}
