package leetcode3894

// https://leetcode.com/problems/traffic-signal-color/
//
// Time Complexity: O(1)
// Space Complexity: O(1)
func trafficSignal(timer int) string {
	switch {
	case timer == 0:
		return "Green"
	case timer == 30:
		return "Orange"
	case timer > 30 && timer <= 90:
		return "Red"
	}
	return "Invalid"
}
