package group_anagrams

import (
	"slices"
	"strings"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		strs []string
		want [][]string
	}{
		{
			name: "example 1 multiple anagram groups",
			strs: []string{"act", "pots", "tops", "cat", "stop", "hat"},
			want: [][]string{{"hat"}, {"act", "cat"}, {"stop", "pots", "tops"}},
		},
		{
			name: "example 2 single character",
			strs: []string{"x"},
			want: [][]string{{"x"}},
		},
		{
			name: "example 3 single empty string",
			strs: []string{""},
			want: [][]string{{""}},
		},
		{
			name: "empty input",
			strs: []string{},
			want: [][]string{},
		},
		{
			name: "duplicates empty strings and different character frequencies",
			strs: []string{"", "aab", "abb", "aba", "", "aab", "bba", "ab", "ba", "aabb"},
			want: [][]string{{"", ""}, {"aab", "aba", "aab"}, {"abb", "bba"}, {"ab", "ba"}, {"aabb"}},
		},
		{
			name: "no anagrams with equal character sums",
			strs: []string{"ad", "bc", "a", "z"},
			want: [][]string{{"ad"}, {"bc"}, {"a"}, {"z"}},
		},
		{
			name: "maximum length strings with alphabet boundary characters",
			strs: []string{
				strings.Repeat("a", 99) + "z",
				"z" + strings.Repeat("a", 99),
				strings.Repeat("a", 100),
				strings.Repeat("z", 100),
			},
			want: [][]string{
				{strings.Repeat("a", 99) + "z", "z" + strings.Repeat("a", 99)},
				{strings.Repeat("a", 100)},
				{strings.Repeat("z", 100)},
			},
		},
		{
			name: "maximum input size with all identical strings",
			strs: slices.Repeat([]string{"abc"}, 10_000),
			want: [][]string{slices.Repeat([]string{"abc"}, 10_000)},
		},
	}

	normalize := func(groups [][]string) {
		for _, group := range groups {
			slices.Sort(group)
		}
		slices.SortFunc(groups, func(a, b []string) int {
			return slices.Compare(a, b)
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := groupAnagrams(tt.strs)
			normalize(got)
			normalize(tt.want)
			if !slices.EqualFunc(got, tt.want, func(a, b []string) bool {
				return slices.Equal(a, b)
			}) {
				t.Errorf("groupAnagrams() = %v, want %v", got, tt.want)
			}
		})
	}
}
