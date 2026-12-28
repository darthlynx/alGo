package leetcode3964

// https://leetcode.com/problems/minimum-lights-to-illuminate-a-road/
//
// Time Complexity: O(n)
// Space Complexity: O(n)
func minLights(lights []int) int {
	n := len(lights) + 1
	prefix := make([]int, n)

	for i, v := range lights {
		if v > 0 {
			prefix[max(0, i-v)]++
			prefix[min(n-1, i+v+1)]--
		}
	}

	state := 0
	toTurn := 0
	next := 0
	for i := 0; i < n-1; i++ {
		state += prefix[i]
		if state == 0 && i >= next {
			toTurn++
			next = i + 3
		}
	}

	return toTurn
}
