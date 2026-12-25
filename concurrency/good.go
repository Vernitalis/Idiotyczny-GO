package concurrency

// SumSquares computes the sum of squares of nums the idiomatic way:
// each goroutine computes its own result independently and sends it
// over a channel instead of reaching into shared state. There is no
// mutex and no shared variable being mutated from multiple goroutines —
// the one goroutine reading from the channel owns the total.
func SumSquares(nums []int) int {
	results := make(chan int)

	for _, n := range nums {
		go func(n int) {
			results <- n * n
		}(n)
	}

	total := 0
	for range nums {
		total += <-results
	}

	return total
}
