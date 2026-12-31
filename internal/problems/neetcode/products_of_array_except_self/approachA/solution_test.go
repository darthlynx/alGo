package approacha

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "example with positive numbers",
			nums: []int{1, 2, 4, 6},
			want: []int{48, 24, 12, 8},
		},
		{
			name: "example with zero and negative number",
			nums: []int{-1, 0, 1, 2, 3},
			want: []int{0, -6, 0, 0, 0},
		},
		{
			name: "minimum length with minimum and maximum values",
			nums: []int{-30, 30},
			want: []int{30, -30},
		},
		{
			name: "zero at beginning",
			nums: []int{0, 2, 3, 4},
			want: []int{24, 0, 0, 0},
		},
		{
			name: "zero at end",
			nums: []int{2, 3, 4, 0},
			want: []int{0, 0, 0, 24},
		},
		{
			name: "multiple zeros with nonzero values",
			nums: []int{0, -2, 0, 3},
			want: []int{0, 0, 0, 0},
		},
		{
			name: "all zeros",
			nums: []int{0, 0},
			want: []int{0, 0},
		},
		{
			name: "repeated positive values",
			nums: []int{2, 2, 2, 2},
			want: []int{8, 8, 8, 8},
		},
		{
			name: "all negative values",
			nums: []int{-1, -2, -3, -4},
			want: []int{-24, -12, -8, -6},
		},
		{
			name: "mixed signs without zeros",
			nums: []int{-1, 2, -3, 4},
			want: []int{-24, 12, -8, 6},
		},
		{
			name: "large products within signed 32 bit range",
			nums: []int{30, 30, 30, 30, 30, 30, 2},
			want: []int{48600000, 48600000, 48600000, 48600000, 48600000, 48600000, 729000000},
		},
		{
			name: "maximum length with all ones",
			nums: slices.Repeat([]int{1}, 100000),
			want: slices.Repeat([]int{1}, 100000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := productExceptSelf(tt.nums)
			if len(got) != len(tt.want) {
				t.Fatalf("productExceptSelf() returned %d elements, want %d", len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if got[i] != want {
					t.Fatalf("productExceptSelf()[%d] = %d, want %d", i, got[i], want)
				}
			}
		})
	}
}
