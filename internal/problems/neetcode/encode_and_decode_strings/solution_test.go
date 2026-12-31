package encode_and_decode_strings

import (
	"slices"
	"strings"
	"testing"
)

func TestSolutionRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{
			name: "example with two words",
			want: []string{"Hello", "World"},
		},
		{
			name: "example with one empty string",
			want: []string{""},
		},
		{
			name: "empty list",
			want: []string{},
		},
		{
			name: "multiple empty strings",
			want: []string{"", "", ""},
		},
		{
			name: "leading middle and trailing empty strings",
			want: []string{"", "hello", "", "", "world", ""},
		},
		{
			name: "repeated strings",
			want: []string{"same", "same", "same"},
		},
		{
			name: "two characters in first string",
			want: []string{"ab", "c"},
		},
		{
			name: "two characters in second string",
			want: []string{"a", "bc"},
		},
		{
			name: "digits and delimiter characters in strings",
			want: []string{"#", "##", "0#", "12#abc", "0123456789", "a#b#c"},
		},
		{
			name: "whitespace control and high byte values",
			want: []string{" ", "\t\n\r", "a\x00b", "\x01\x1f\x7f\x80\xfe\xff", " trailing "},
		},
		{
			name: "string lengths around decimal boundaries",
			want: []string{
				strings.Repeat("a", 9),
				strings.Repeat("b", 10),
				strings.Repeat("c", 99),
				strings.Repeat("d", 100),
				strings.Repeat("e", 199),
			},
		},
		{
			name: "maximum list size and string length",
			want: slices.Repeat([]string{strings.Repeat("x", 199)}, 99),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Decode(Encode()) panicked: %v", r)
				}
			}()

			sender := &Solution{}
			receiver := &Solution{}
			got := receiver.Decode(sender.Encode(slices.Clone(tt.want)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Decode(Encode()) = %v, want %v", got, tt.want)
			}
		})
	}
}
