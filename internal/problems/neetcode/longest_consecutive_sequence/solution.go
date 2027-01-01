package longest_consecutive_sequence

// https://neetcode.io/problems/longest-consecutive-sequence/question?list=neetcode150
//
// Time Complexity: O(n)
// Space Complexity: O(n)
func longestConsecutive(nums []int) int {
	set := make(map[int]bool)

	for _, num := range nums {
		set[num] = true
	}

	longest := 0
	for num := range set {
		if !set[num-1] {
			length := 1
			for set[num+length] {
				length++
			}
			longest = max(longest, length)
		}
	}

	return longest
}
