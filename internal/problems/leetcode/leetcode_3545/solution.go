package leetcode3545

import "slices"

// https://leetcode.com/problems/minimum-deletions-for-at-most-k-distinct-characters/
//
// Time Complexity: O(n), where n is the length of the string s.
// Space Complexity: O(1)
func minDeletion(s string, k int) int {
	freq := make([]int, 26)
	for _, ch := range s {
		freq[ch-'a']++
	}

	slices.Sort(freq)

	deletions := 0
	for i := 0; i < len(freq)-k; i++ {
		deletions += freq[i]
	}

	return deletions
}
