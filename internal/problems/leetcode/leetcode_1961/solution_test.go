package leetcode1961

import "testing"

func TestIsPrefixString(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		words []string
		want  bool
	}{
		{"example 1 matches first three words", "iloveleetcode", []string{"i", "love", "leetcode", "apples"}, true},
		{"example 2 cannot skip the first word", "iloveleetcode", []string{"apples", "i", "love", "leetcode"}, false},
		{"single character matches the only word", "a", []string{"a"}, true},
		{"string ends inside a word", "aaaa", []string{"aa", "aaa"}, false},
		{"all words combined are too short", "aaaa", []string{"a", "a"}, false},
		{"equal length concatenation has different characters", "abcd", []string{"ab", "ce"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPrefixString(tt.s, tt.words); got != tt.want {
				t.Errorf("isPrefixString() = %v, want %v", got, tt.want)
			}
		})
	}
}
