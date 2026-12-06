package factorial

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func calcFactorial(n int) int {
	result := 1
	for n > 1 {
		result *= n
		n--
	}
	return result
}
