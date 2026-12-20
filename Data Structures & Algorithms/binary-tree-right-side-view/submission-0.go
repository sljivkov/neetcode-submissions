/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
	res := make([]int, 0)

	if root == nil {
		return res
	}

	q := []*TreeNode{root}

	for len(q) > 0 {
		qLen := len(q)
		rightSide := 0

		for range qLen {
			node := q[0]

			q = q[1:]

			if node != nil {
				rightSide = node.Val

				if node.Left != nil { // add new node left first
					q = append(q, node.Left)
				}

				if node.Right != nil { // add new node
					q = append(q, node.Right)
				}
			}
		}

		res = append(res, rightSide)
	}

	return res
}