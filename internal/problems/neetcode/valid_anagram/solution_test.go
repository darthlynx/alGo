package valid_anagram

import (
	"strings"
	"testing"
)

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		{
			name: "example reordered repeated letters",
			s:    "racecar",
			t:    "carrace",
			want: true,
		},
		{
			name: "example different letters",
			s:    "jar",
			t:    "jam",
			want: false,
		},
		{
			name: "example identical single letters",
			s:    "x",
			t:    "x",
			want: true,
		},
		{
			name: "both strings empty",
			s:    "",
			t:    "",
			want: true,
		},
		{
			name: "one string empty",
			s:    "a",
			t:    "",
			want: false,
		},
		{
			name: "same letters with different lengths",
			s:    "aa",
			t:    "aaa",
			want: false,
		},
		{
			name: "same length and letters with different frequencies",
			s:    "aab",
			t:    "abb",
			want: false,
		},
		{
			name: "all lowercase letters in reverse order",
			s:    "abcdefghijklmnopqrstuvwxyz",
			t:    "zyxwvutsrqponmlkjihgfedcba",
			want: true,
		},
		{
			name: "maximum length all same letter",
			s:    strings.Repeat("z", 50_000),
			t:    strings.Repeat("z", 50_000),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAnagram(tt.s, tt.t); got != tt.want {
				t.Errorf("isAnagram() = %v, want %v", got, tt.want)
			}
		})
	}
}
