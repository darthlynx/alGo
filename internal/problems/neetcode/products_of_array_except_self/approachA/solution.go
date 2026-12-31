package approacha

// https://neetcode.io/problems/products-of-array-discluding-self/question?list=neetcode150
//
// Time Complexity: O(n), where n is the length of nums
// Space Complexity: O(n)
func productExceptSelf(nums []int) []int {
	n := len(nums)
	prefixRight := make([]int, n)
	prefixLeft := make([]int, n)

	for i, num := range nums {
		res := num
		if i > 0 {
			res *= prefixLeft[i-1]
		}
		prefixLeft[i] = res
	}
	for i := n - 1; i >= 0; i-- {
		res := nums[i]
		if i < n-1 {
			res *= prefixRight[i+1]
		}
		prefixRight[i] = res
	}

	result := make([]int, n)
	for i := range n {
		res := 1
		if i-1 >= 0 {
			res *= prefixLeft[i-1]
		}
		if i+1 < n {
			res *= prefixRight[i+1]
		}
		result[i] = res
	}
	return result
}
