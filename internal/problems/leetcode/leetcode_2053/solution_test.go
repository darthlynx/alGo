package leetcode2053

import (
	"slices"
	"testing"
)

func TestKthDistinct(t *testing.T) {
	tests := []struct {
		name string
		arr  []string
		k    int
		want string
	}{
		{
			name: "example one with interleaved duplicates",
			arr:  []string{"d", "b", "c", "b", "c", "a"},
			k:    2,
			want: "a",
		},
		{
			name: "example two preserves input order",
			arr:  []string{"aaa", "aa", "a"},
			k:    1,
			want: "aaa",
		},
		{
			name: "example three has fewer than k distinct strings",
			arr:  []string{"a", "b", "a"},
			k:    3,
			want: "",
		},
		{
			name: "empty input",
			arr:  []string{},
			k:    1,
			want: "",
		},
		{
			name: "single element",
			arr:  []string{"a"},
			k:    1,
			want: "a",
		},
		{
			name: "last distinct string when k equals array length",
			arr:  []string{"z", "m", "a"},
			k:    3,
			want: "a",
		},
		{
			name: "first string repeats later in the array",
			arr:  []string{"a", "b", "c", "a"},
			k:    1,
			want: "b",
		},
		{
			name: "all strings equal at maximum input sizes",
			arr:  slices.Repeat([]string{"abcde"}, 1000),
			k:    1000,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kthDistinct(tt.arr, tt.k); got != tt.want {
				t.Errorf("kthDistinct() = %v, want %v", got, tt.want)
			}
		})
	}
}
