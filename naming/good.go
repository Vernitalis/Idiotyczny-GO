package naming

// UserAccount uses MixedCaps, Go's standard for multi-word identifiers.
type UserAccount struct {
	UserID   int
	UserName string
	Active   bool
}

// SumOfPositives keeps a short, clear name and uses short variable
// names (n, total) in the small scope where their meaning is obvious
// from context — exactly as Effective Go recommends.
func SumOfPositives(nums []int) int {
	total := 0
	for _, n := range nums {
		if n > 0 {
			total += n
		}
	}
	return total
}
