package valid_anagram

// https://neetcode.io/problems/is-anagram/question?list=neetcode150
//
// Time Complexity: O(n)
// Space Complexity: O(1)
func isAnagram(s string, t string) bool {
	var charsS [26]int
	for _, ch := range s {
		charsS[ch-'a']++
	}

	var charsT [26]int
	for _, ch := range t {
		charsT[ch-'a']++
	}

	return charsS == charsT
}
