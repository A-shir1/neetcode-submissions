func hasDuplicate(nums []int) bool {
    dup := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		if _, ok := dup[nums[i]]; ok {
			return true
		} else {
			dup[nums[i]] = 1
		}
	}
	return false
}
