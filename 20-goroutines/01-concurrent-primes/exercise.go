package concurrentprimes

import (
	"runtime"
	"sort"
	"sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func GeneratePrimes(n int) []int {
	primes := []int{}
	if n < 2 {
		return primes
	}

	candidates := make(chan int)
	results := make(chan int)
	workerCount := runtime.GOMAXPROCS(0)
	if workerCount > n-1 {
		workerCount = n - 1
	}

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer workers.Done()
			for candidate := range candidates {
				if isPrime(candidate) {
					results <- candidate
				}
			}
		}()
	}

	go func() {
		for candidate := 2; candidate < n; candidate++ {
			candidates <- candidate
		}
		candidates <- n
		close(candidates)
		workers.Wait()
		close(results)
	}()

	for prime := range results {
		primes = append(primes, prime)
	}
	sort.Ints(primes)
	return primes
}

func isPrime(n int) bool {
	for divisor := 2; divisor <= n/divisor; divisor++ {
		if n%divisor == 0 {
			return false
		}
	}
	return true
}
