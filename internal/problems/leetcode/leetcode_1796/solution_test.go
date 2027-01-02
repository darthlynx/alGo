package leetcode1796

import (
	"strings"
	"testing"
)

func TestSecondHighest(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"example with multiple distinct digits", "dfa12321afd", 2},
		{"example with one repeated digit", "abc1111", -1},
		{"empty input outside problem constraints", "", -1},
		{"letters only", "abcdefghijklmnopqrstuvwxyz", -1},
		{"single zero digit", "0", -1},
		{"ascending digits", "0123456789", 8},
		{"descending digits", "9876543210", 8},
		{"second largest improves after repeated maximum", "9198", 8},
		{"zero is second largest with duplicate digits", "9900", 0},
		{"maximum length with second distinct digit at end", strings.Repeat("9", 499) + "8", 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := secondHighest(tt.s)
			if got != tt.want {
				t.Errorf("secondHighest() = %v, want %v", got, tt.want)
			}
		})
	}
}
