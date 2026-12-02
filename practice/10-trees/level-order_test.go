package trees

import (
	"reflect"
	"testing"
)

func TestLevelOrder(t *testing.T) {
	leftChain := &TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}}}
	balanced := &TreeNode{
		Val: 4,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 1},
			Right: &TreeNode{Val: 3},
		},
		Right: &TreeNode{
			Val:   6,
			Left:  &TreeNode{Val: 5},
			Right: &TreeNode{Val: 7},
		},
	}

	tests := []struct {
		name string
		root *TreeNode
		want [][]int
	}{
		{"nil", nil, [][]int{}},
		{"single", &TreeNode{Val: 1}, [][]int{{1}}},
		{"small bst", NewBST(2, 1, 3), [][]int{{2}, {1, 3}}},
		{"right chain bst", NewBST(1, 2, 3), [][]int{{1}, {2}, {3}}},
		{"balanced bst", NewBST(10, 5, 15, 3, 7, 12, 20), [][]int{{10}, {5, 15}, {3, 7, 12, 20}}},
		{"left chain", leftChain, [][]int{{1}, {2}, {3}}},
		{"perfect tree", balanced, [][]int{{4}, {2, 6}, {1, 3, 5, 7}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LevelOrder(tt.root)
			if len(got) != len(tt.want) {
				t.Fatalf("LevelOrder() returned %d levels, want %d: %v", len(got), len(tt.want), got)
			}
			if len(tt.want) > 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LevelOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}
