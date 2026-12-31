package approachb

// https://leetcode.com/problems/find-center-of-star-graph/
//
// Time Complexity: O(1)
// Space Complexity: O(1)
func findCenter(edges [][]int) int {
	a, b := edges[0][0], edges[0][1]

	if a == edges[1][0] || a == edges[1][1] {
		return a
	}

	return b
}
