package longest_consecutive_sequence

import "testing"

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"example with duplicates and gaps", []int{2, 20, 4, 10, 3, 4, 5}, 4},
		{"example with a sequence starting at zero", []int{0, 3, 2, 5, 4, 6, 1, 1}, 7},
		{"empty input", []int{}, 0},
		{"nil input", nil, 0},
		{"single element", []int{42}, 1},
		{"all same values", []int{5, 5, 5, 5}, 1},
		{"no consecutive values", []int{8, -4, 2, 6}, 1},
		{"descending sequence crossing zero", []int{2, 1, 0, -1, -2}, 5},
		{"separate sequences at value boundaries", []int{-1_000_000_000, -999_999_999, 1_000_000_000, 999_999_998, 999_999_999}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := longestConsecutive(tt.nums)
			if got != tt.want {
				t.Errorf("longestConsecutive() = %v, want %v", got, tt.want)
			}
		})
	}
}
