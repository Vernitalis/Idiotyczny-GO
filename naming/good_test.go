package naming

import "testing"

func TestSumOfPositives(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"empty", []int{}, 0},
		{"all positive", []int{1, 2, 3}, 6},
		{"mixed signs", []int{-1, 2, -3, 4}, 6},
		{"all negative", []int{-1, -2}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumOfPositives(tt.nums); got != tt.want {
				t.Errorf("SumOfPositives(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}

func TestSumOfPositives_MatchesLegacyImplementation(t *testing.T) {
	nums := []int{5, -2, 7, -8, 1}
	if got, want := SumOfPositives(nums), Sum_Of_Positive_Numbers(nums); got != want {
		t.Errorf("SumOfPositives(%v) = %d, want %d (to match legacy)", nums, got, want)
	}
}
