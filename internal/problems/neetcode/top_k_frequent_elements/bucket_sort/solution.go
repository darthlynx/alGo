package bucket_sort

// https://neetcode.io/problems/top-k-elements-in-list/question?list=neetcode150
//
// Time Complexity: O(n), where n is the length of nums
// Space Complexity: O(n)
func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, num := range nums {
		freq[num]++
	}

	// creating buckets based on the occurance.
	// each bucket holds the numbers that occur exactly `count` times
	buckets := make([][]int, len(nums)+1)
	for num, count := range freq {
		buckets[count] = append(buckets[count], num)
	}

	result := make([]int, 0, k)
	for count := len(nums); count > 0 && len(result) < k; count-- {
		result = append(result, buckets[count]...)
	}

	return result
}
