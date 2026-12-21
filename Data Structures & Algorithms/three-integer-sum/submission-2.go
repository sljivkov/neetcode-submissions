func threeSum(nums []int) [][]int {
	res := make([][]int, 0)
	sort.Ints(nums)

	for i, target := range nums {
		if i > 0 && target == nums[i-1] {
			continue
		}
		
		l,r := i+1, len(nums) - 1

		for l < r {
			if -target == nums[l] + nums[r] {
				res = append(res, []int{nums[l], nums[r], target})
				l++
				for l < r && nums[l] == nums[l-1] {
					l++
				}
			} else if -target > nums[l] + nums[r] {
				l++
			} else {
				r--
			}
		}
	}

	return res
}

