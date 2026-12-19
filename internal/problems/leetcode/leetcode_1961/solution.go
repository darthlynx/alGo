package leetcode1961

import "strings"

// https://leetcode.com/problems/check-if-string-is-a-prefix-of-array/description/
//
// Time Complexity: O(n), where n is the length of the string s.
// Space Complexity: O(n)
func isPrefixString(s string, words []string) bool {
	var prefix strings.Builder

	for _, word := range words {
		prefix.WriteString(word)
		if prefix.Len() > len(s) {
			return false
		}
		if prefix.Len() == len(s) {
			if prefix.String() == s {
				return true
			}
		}
	}

	return false
}
