func twoSum(numbers []int, target int) []int {
	l, r := 0, len(numbers) - 1 
	for l < r {
		left := numbers[l]
		right := numbers[r]
		if target == left + right {
			return []int{l+1, r+1}
		} else if target > left + right {
			l++
		} else {
			r--
		}
	}
	return []int{}
}
