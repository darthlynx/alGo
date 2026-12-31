package group_anagrams

// https://neetcode.io/problems/anagram-groups/question?list=neetcode150
//
// Time Complexity: O(n * k), where n is the number of strings and k is the maximum length of a string
// Space Complexity: O(n * k), where n is the number of strings and k is the maximum length of a string
func groupAnagrams(strs []string) [][]string {
	anagrams := make(map[[26]int][]string, len(strs))

	for _, str := range strs {
		var chars [26]int
		for _, ch := range str {
			chars[ch-'a']++
		}
		anagrams[chars] = append(anagrams[chars], str)
	}

	groups := make([][]string, 0, len(anagrams))
	for _, group := range anagrams {
		groups = append(groups, group)
	}
	return groups
}
