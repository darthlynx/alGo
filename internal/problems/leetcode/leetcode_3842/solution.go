package leetcode3842

// https://leetcode.com/problems/toggle-light-bulbs/
//
// Time Complexity: O(n)
// Space Complexity: O(1)
func toggleLightBulbs(bulbs []int) []int {
	var on [101]bool

	for _, bulb := range bulbs {
		on[bulb] = !on[bulb]
	}

	res := make([]int, 0, min(len(bulbs), 100))

	for bulb, isOn := range on {
		if isOn {
			res = append(res, bulb)
		}
	}

	return res
}
