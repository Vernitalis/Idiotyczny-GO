// Package earlyreturn demonstrates preferring early returns over deeply
// nested if/else chains.
//
// Source: Go Code Review Comments — Indent Error Flow
// (https://go.dev/wiki/CodeReviewComments#indent-error-flow)
package earlyreturn

import "fmt"

// ValidateOrderBad nests every success case one level deeper than the
// last, building a "staircase" that is hard to scan: the actual happy
// path (fmt.Sprintf at the bottom) is buried three levels of
// indentation deep, and every condition has an "else" that isn't
// needed because the "if" branch already returns.
func ValidateOrderBad(quantity int, price float64, country string) (string, error) {
	if quantity > 0 {
		if price > 0 {
			if country != "" {
				return fmt.Sprintf("order: %d x $%.2f, ship to %s", quantity, price, country), nil
			} else {
				return "", fmt.Errorf("country is required")
			}
		} else {
			return "", fmt.Errorf("price must be positive, got %.2f", price)
		}
	} else {
		return "", fmt.Errorf("quantity must be positive, got %d", quantity)
	}
}
