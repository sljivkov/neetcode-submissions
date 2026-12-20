/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
	res := true
	var dfs func(*TreeNode) int
	dfs = func(root *TreeNode) int {
		if root == nil || !res {
			return 0
		}

		l, r := dfs(root.Left), dfs(root.Right)

		if (l-r) > 1 || (r-l) > 1 {
			res = false
		}

		return max(l, r) + 1
	}

	dfs(root)

	return res
}