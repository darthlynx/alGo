package top_k_frequent_elements

import "slices"

// https://neetcode.io/problems/top-k-elements-in-list/question?list=neetcode150
//
// Time Complexity: O(n log n), where n is the length of nums
// Space Complexity: O(n)
func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))

	for _, num := range nums {
		freq[num]++
	}

	flatFreq := make([][2]int, 0, len(freq))
	for num, count := range freq {
		flatFreq = append(flatFreq, [2]int{num, count})
	}

	slices.SortFunc(flatFreq, func(a, b [2]int) int {
		if a[1] == b[1] {
			return b[0] - a[0]
		}
		return b[1] - a[1]
	})

	result := make([]int, 0, k)
	for i := range k {
		result = append(result, flatFreq[i][0])
	}
	return result
}
