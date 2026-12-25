package concurrency

import "testing"

func TestSumSquares(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"empty", []int{}, 0},
		{"single", []int{3}, 9},
		{"several", []int{1, 2, 3, 4}, 1 + 4 + 9 + 16},
		{"negatives", []int{-2, 2}, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumSquares(tt.nums); got != tt.want {
				t.Errorf("SumSquares(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

func TestSumSquaresBad_SameResultAsGood(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	if got, want := SumSquaresBad(nums), SumSquares(nums); got != want {
		t.Errorf("SumSquaresBad(%v) = %d, want %d (same as SumSquares)", nums, got, want)
	}
}
