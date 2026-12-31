package encode_and_decode_strings

import (
	"strconv"
	"strings"
)

// https://neetcode.io/problems/string-encode-and-decode/question?list=neetcode150
type Solution struct{}

const divider = '#'

func (s *Solution) Encode(strs []string) string {
	var builder strings.Builder
	for _, str := range strs {
		builder.WriteString(strconv.Itoa(len(str)))
		builder.WriteByte(divider)
		builder.WriteString(str)
	}
	return builder.String()
}

func (s *Solution) Decode(encoded string) []string {
	decoded := []string{}

	length := 0
	for i := 0; i < len(encoded); {
		if encoded[i] == divider {
			start := i + 1
			decoded = append(decoded, encoded[start:start+length])
			i = start + length
			length = 0
		} else {
			digit := int(encoded[i] - '0')
			length = length*10 + digit
			i++
		}
	}
	return decoded
}
