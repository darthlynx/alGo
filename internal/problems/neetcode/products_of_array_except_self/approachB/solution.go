package approachb

// https://neetcode.io/problems/products-of-array-discluding-self/question?list=neetcode150
//
// Time Complexity: O(n), where n is the length of nums
// Space Complexity: O(1) auxiliary space, excluding the output array
func productExceptSelf(nums []int) []int {
	n := len(nums)
	result := make([]int, n)

	prefix := 1
	for i, num := range nums {
		result[i] = prefix
		prefix *= num
	}

	suffix := 1
	for i := n - 1; i >= 0; i-- {
		result[i] *= suffix
		suffix *= nums[i]
	}

	return result
}
