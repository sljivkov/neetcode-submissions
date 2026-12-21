func search(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		temp := (l + r) / 2
		if target == nums[temp] {
			return temp
		} else if target > nums[temp] {
			l = temp + 1
		} else {
			r = temp - 1
		}
	}

	return -1
}
