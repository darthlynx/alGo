package two_sum

import "testing"

func BenchmarkTwoSum(b *testing.B) {
	nums := make([]int, 10_000)
	for i := range nums {
		nums[i] = i
	}
	target := nums[len(nums)-2] + nums[len(nums)-1] // worst case

	for _, tc := range []struct {
		name string
		fn   func([]int, int) []int
	}{
		{"impl=lookup", twoSum2},
		{"impl=j", twoSum1},
		{"impl=3", twoSum3},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				tc.fn(nums, target)
			}
		})
	}
}
