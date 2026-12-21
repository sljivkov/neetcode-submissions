func maxProfit(prices []int) int {
	res := 0

	l, r := 0, 1

	for l <= len(prices) - 2 {
		for r <= len(prices) - 1 && prices[l] < prices[r] {
			res = max(res, prices[r] - prices[l])
			r++
		}
		l = r
		r++
		
	}
	return res
}
