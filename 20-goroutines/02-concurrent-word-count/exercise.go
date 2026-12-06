package wordcount

import "strings"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func CountWords(texts []string) map[string]int {
	counts := make(chan map[string]int)
	for _, text := range texts {
		go func(text string) {
			local := make(map[string]int)
			for _, word := range strings.Fields(text) {
				local[word]++
			}
			counts <- local
		}(text)
	}

	total := make(map[string]int)
	for range texts {
		for word, count := range <-counts {
			total[word] += count
		}
	}
	return total
}
