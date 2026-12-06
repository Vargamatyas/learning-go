package narithmetic

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// nArithmetic returns the result of an arithmetic operation over "n" elements.
func nArithmetic(elems [10]int) int {
	sum := 0
	for _, elem := range elems {
		sum += elem
	}
	return sum
}
