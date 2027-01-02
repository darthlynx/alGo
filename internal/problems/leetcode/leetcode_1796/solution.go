package leetcode1796

// https://leetcode.com/problems/second-largest-digit-in-a-string/
//
// Time Complexity: O(n)
// Space Complexity: O(1)
func secondHighest(s string) int {
	biggest := -1
	secondBiggest := -1

	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			num := int(ch - '0')
			if num > biggest {
				secondBiggest = biggest
				biggest = num
			} else if num > secondBiggest && num < biggest {
				secondBiggest = num
			}
		}
	}
	return secondBiggest
}
