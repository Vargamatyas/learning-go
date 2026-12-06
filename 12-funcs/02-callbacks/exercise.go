package calculator

import "math"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

type OperationType int

const (
	Add OperationType = iota
	Subtract
	Multiply
)

var operations = map[OperationType]struct {
	name string
	eval func(float64, float64) float64
}{
	Add:      {"Add", func(a, b float64) float64 { return a + b }},
	Subtract: {"Subtract", func(a, b float64) float64 { return a - b }},
	Multiply: {"Multiply", func(a, b float64) float64 { return a * b }},
}

func (op OperationType) String() string {
	if operation, ok := operations[op]; ok {
		return operation.name
	}
	return "Unknown"
}

func Calculate(op OperationType, a, b float64) float64 {
	if operation, ok := operations[op]; ok {
		return operation.eval(a, b)
	}
	return math.NaN()
}
