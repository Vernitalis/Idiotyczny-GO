package earlyreturn

import "fmt"

// ValidateOrder handles each error case with an early return and no
// "else" branch. The function reads top-to-bottom at a single
// indentation level, and the happy path sits naturally at the end.
func ValidateOrder(quantity int, price float64, country string) (string, error) {
	if quantity <= 0 {
		return "", fmt.Errorf("quantity must be positive, got %d", quantity)
	}
	if price <= 0 {
		return "", fmt.Errorf("price must be positive, got %.2f", price)
	}
	if country == "" {
		return "", fmt.Errorf("country is required")
	}

	return fmt.Sprintf("order: %d x $%.2f, ship to %s", quantity, price, country), nil
}
