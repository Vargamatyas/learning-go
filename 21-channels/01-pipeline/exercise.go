package pipeline

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func generator(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, num := range nums {
			out <- num
		}
	}()
	return out
}

func multiplier(in <-chan int) <-chan float32 {
	out := make(chan float32)
	go func() {
		defer close(out)
		for num := range in {
			out <- float32(num) * 5
		}
	}()
	return out
}

func collector(in <-chan float32) []float32 {
	var values []float32
	for value := range in {
		values = append(values, value)
	}
	return values
}
