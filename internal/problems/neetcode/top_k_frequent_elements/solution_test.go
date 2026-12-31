package top_k_frequent_elements

import (
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{
			name: "example 1 two most frequent elements",
			nums: []int{1, 2, 2, 3, 3, 3},
			k:    2,
			want: []int{2, 3},
		},
		{
			name: "example 2 all identical elements",
			nums: []int{7, 7},
			k:    1,
			want: []int{7},
		},
		{
			name: "single element",
			nums: []int{0},
			k:    1,
			want: []int{0},
		},
		{
			name: "unsorted boundary values with tied top frequencies",
			nums: []int{-1000, 1000, 0, -1000, 5, 0, 1000, 0, -1000},
			k:    2,
			want: []int{-1000, 0},
		},
		{
			name: "all distinct elements with k equal to distinct count",
			nums: []int{1000, -1000, 5, 0},
			k:    4,
			want: []int{-1000, 0, 5, 1000},
		},
		{
			name: "maximum input size with all identical elements",
			nums: slices.Repeat([]int{1000}, 10_000),
			k:    1,
			want: []int{1000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := topKFrequent(tt.nums, tt.k)
			slices.Sort(got)
			slices.Sort(tt.want)
			if !slices.Equal(got, tt.want) {
				t.Errorf("topKFrequent() = %v, want %v", got, tt.want)
			}
		})
	}
}
