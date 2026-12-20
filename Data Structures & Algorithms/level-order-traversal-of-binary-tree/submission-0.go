/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
	res := make([][]int, 0)

	if root == nil {
		return res
	}

	q := []*TreeNode{root}

	for len(q) > 0 {
		qLen := len(q)
		level := []int{}

		for range qLen {
			node := q[0] // take leftmost

			q = q[1:] // drop left most

			level = append(level, node.Val) // add it to the level

			if node.Left != nil { // add new node left first
				q = append(q, node.Left)
			}

			if node.Right != nil { // add new node
				q = append(q, node.Right)
			}
		}

		res = append(res, level)
	}

	return res
}