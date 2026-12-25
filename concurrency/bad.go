// Package concurrency demonstrates Go's preference for communicating
// over channels instead of sharing memory protected by locks.
//
// Source: Go Blog — "Share Memory by Communicating"
// (https://go.dev/blog/codelab-share)
// Source: A Tour of Go — Concurrency
// (https://go.dev/tour/concurrency)
package concurrency

import (
	"sync"
)

// SumSquaresBad computes the sum of squares of nums using several
// goroutines that all mutate ONE shared accumulator, protected by a
// mutex taken on every single addition. It works, but every goroutine
// fights over the same lock, the result variable is reached into from
// many places, and the control flow is harder to follow than it needs
// to be for such a simple, data-parallel task.
func SumSquaresBad(nums []int) int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	total := 0

	for _, n := range nums {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			square := n * n

			mu.Lock()
			total += square
			mu.Unlock()
		}(n)
	}

	wg.Wait()
	return total
}
