package trees

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Insert inserts v into the binary search tree rooted at node and returns
// the root of the resulting tree. Duplicates are ignored.
func Insert(node *TreeNode, v int) *TreeNode {
	if node == nil {
		return &TreeNode{Val: v}
	}
	switch {
	case v < node.Val:
		node.Left = Insert(node.Left, v)
	case v > node.Val:
		node.Right = Insert(node.Right, v)
	}
	return node
}

// NewBST builds a binary search tree by inserting vals in order.
func NewBST(vals ...int) *TreeNode {
	var root *TreeNode
	for _, v := range vals {
		root = Insert(root, v)
	}
	return root
}
