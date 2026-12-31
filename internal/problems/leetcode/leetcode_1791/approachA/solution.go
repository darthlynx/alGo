package approacha

// https://leetcode.com/problems/find-center-of-star-graph/
//
// Time Complexity: O(1) - for the star graph we need to process not more than 2 edges
// Space Complexity: O(1)
func findCenter(edges [][]int) int {
	seen := make(map[int]int)

	for i := range edges {
		for j := range edges[0] {
			seen[edges[i][j]]++
			if seen[edges[i][j]] > 1 {
				return edges[i][j]
			}
		}
	}

	return -1
}
