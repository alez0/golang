package trees

import "testing"

func TestIsValidBST(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want bool
	}{
		{"nil", nil, true},
		{"single node", &TreeNode{Val: 1}, true},
		{"small bst", NewBST(2, 1, 3), true},
		{"valid but right-heavy", NewBST(5, 1, 4), true},
		{"balanced bst", NewBST(10, 5, 15, 3, 7, 12, 20), true},
		{"parent-only check is not enough", &TreeNode{
			Val:  10,
			Left: &TreeNode{Val: 5},
			Right: &TreeNode{
				Val:  15,
				Left: &TreeNode{Val: 6},
			},
		}, false},
		{"left subtree too big for ancestor", &TreeNode{
			Val:  5,
			Left: &TreeNode{Val: 1},
			Right: &TreeNode{
				Val:   4,
				Left:  &TreeNode{Val: 3},
				Right: &TreeNode{Val: 6},
			},
		}, false},
		{"duplicate on the left", &TreeNode{
			Val:  1,
			Left: &TreeNode{Val: 1},
		}, false},
		{"nested valid", &TreeNode{
			Val:  3,
			Left: &TreeNode{Val: 1},
			Right: &TreeNode{
				Val:   5,
				Left:  &TreeNode{Val: 4},
				Right: &TreeNode{Val: 6},
			},
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidBST(tt.root); got != tt.want {
				t.Errorf("IsValidBST() = %v, want %v", got, tt.want)
			}
		})
	}
}
