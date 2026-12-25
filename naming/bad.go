// Package naming demonstrates Go's naming conventions: MixedCaps instead
// of snake_case, and short names in short scopes.
//
// Source: Effective Go (https://go.dev/doc/effective_go#names)
// Source: Go Code Review Comments — Mixed Caps
// (https://go.dev/wiki/CodeReviewComments#mixed-caps)
package naming

// user_account uses snake_case, which is not idiomatic Go — Go uses
// MixedCaps for multi-word names, never underscores.
type user_account struct {
	user_id       int
	user_name     string
	Is_Active_Now bool
}

// Sum_Of_Positive_Numbers has a needlessly verbose, snake_cased name,
// and reuses long, redundant variable names (accumulator_total,
// current_number_value) inside a tiny, obvious loop body.
func Sum_Of_Positive_Numbers(input_numbers []int) int {
	accumulator_total := 0
	for index_value := 0; index_value < len(input_numbers); index_value++ {
		current_number_value := input_numbers[index_value]
		if current_number_value > 0 {
			accumulator_total = accumulator_total + current_number_value
		}
	}
	return accumulator_total
}
