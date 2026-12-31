package two_sum

// https://neetcode.io/problems/two-integer-sum/history?list=neetcode150
func twoSum1(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		if _, ok := seen[target-num]; ok {
			return []int{seen[target-num], i}
		}
		seen[num] = i
	}

	return []int{}
}

func twoSum2(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		if j, ok := seen[target-num]; ok {
			return []int{j, i}
		}
		seen[num] = i
	}

	return []int{}
}

func twoSum3(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))

	for i, num := range nums {
		if j, ok := seen[target-num]; ok {
			return []int{j, i}
		}
		seen[num] = i
	}

	return []int{}
}
