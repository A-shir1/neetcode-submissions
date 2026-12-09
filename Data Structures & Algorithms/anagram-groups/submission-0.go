func groupAnagrams(strs []string) [][]string {
	res := make(map[string][]string)

	for _, str := range strs {
		sortedStr := SortString(str)
		res[sortedStr] = append(res[sortedStr], str)
	} 

	var ans [][]string

	for _, group := range res {
		ans = append(ans, group)
	}
	return ans
}

func SortString(s string) string {
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool{
		return runes[i] < runes[j]
	})
	return string(runes)
}