package sleepSort

import "time"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func reverseSleepSort(input []uint) []uint {
	const maximum = 50
	var pending [maximum + 1]int
	var results [maximum + 1]chan uint
	start := time.Now()

	for _, item := range input {
		pending[item]++
		if results[item] == nil {
			results[item] = make(chan uint)
		}

		go func(item uint, result chan<- uint) {
			delay := time.Duration(maximum-item) * 10 * time.Millisecond
			time.Sleep(time.Until(start.Add(delay)))
			result <- item
		}(item, results[item])
	}

	// Collect by scheduled wake time so scheduler delays cannot reorder nearby items.
	sorted := make([]uint, 0, len(input))
	for item := maximum; item >= 1; item-- {
		for i := 0; i < pending[item]; i++ {
			sorted = append(sorted, <-results[item])
		}
	}
	return sorted
}
