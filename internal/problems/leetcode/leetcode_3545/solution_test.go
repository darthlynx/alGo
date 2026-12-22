package leetcode3545

import "testing"

func TestMinDeletion(t *testing.T) {
	tests := []struct {
		name string
		s    string
		k    int
		want int
	}{
		{"example 1 removes one distinct character", "abc", 2, 1},
		{"example 2 already has exactly k distinct characters", "aabb", 2, 0},
		{"example 3 removes the less frequent character", "yyyzz", 1, 2},
		{"single character with k above distinct count", "z", 16, 0},
		{"maximum length with all characters identical", "aaaaaaaaaaaaaaaa", 1, 0},
		{"removes multiple character groups with unequal frequencies", "abbbbbccdddddddd", 2, 3},
		{"maximum distinct count with minimum k", "abcdefghijklmnop", 1, 15},
		{"maximum distinct count with maximum k", "abcdefghijklmnop", 16, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minDeletion(tt.s, tt.k); got != tt.want {
				t.Errorf("minDeletion() = %v, want %v", got, tt.want)
			}
		})
	}
}
