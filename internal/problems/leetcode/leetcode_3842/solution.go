package leetcode3842

// https://leetcode.com/problems/toggle-light-bulbs/
//
// Time Complexity: O(n + m log m), where n is the length of bulbs and m is the number of unique bulbs.
// Space Complexity: O(m), where m is the number of unique bulbs.
func toggleLightBulbs(bulbs []int) []int {
	m := make([]int, 101)

	for _, bulb := range bulbs {
		m[bulb]++
	}

	var res []int

	for bulb, toggle := range m {
		if toggle%2 != 0 {
			res = append(res, bulb)
		}
	}

	return res
}
