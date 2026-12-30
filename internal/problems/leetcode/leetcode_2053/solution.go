package leetcode2053

// https://leetcode.com/problems/kth-distinct-string-in-an-array/
//
// Time Complexity: O(n)
// Space Complexity: O(n)
func kthDistinct(arr []string, k int) string {
	freq := make(map[string]int)

	for _, str := range arr {
		freq[str]++
	}

	distinct := 0
	for _, str := range arr {
		if freq[str] == 1 {
			distinct++
			if distinct == k {
				return str
			}
		}
	}
	return ""
}
