package earlyreturn

import "testing"

func TestValidateOrder(t *testing.T) {
	tests := []struct {
		name     string
		quantity int
		price    float64
		country  string
		wantErr  bool
	}{
		{"valid order", 2, 9.99, "PL", false},
		{"zero quantity", 0, 9.99, "PL", true},
		{"negative price", 2, -1, "PL", true},
		{"missing country", 2, 9.99, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateOrder(tt.quantity, tt.price, tt.country)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got result %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == "" {
				t.Fatal("expected a non-empty order summary")
			}
		})
	}
}

func TestValidateOrderBad_MatchesValidateOrder(t *testing.T) {
	good, goodErr := ValidateOrder(3, 5.5, "DE")
	bad, badErr := ValidateOrderBad(3, 5.5, "DE")

	if (goodErr == nil) != (badErr == nil) {
		t.Fatalf("error mismatch: good=%v bad=%v", goodErr, badErr)
	}
	if good != bad {
		t.Fatalf("result mismatch: good=%q bad=%q", good, bad)
	}
}
