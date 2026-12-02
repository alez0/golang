package lists

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// NewList builds a singly linked list from vals and returns its head.
// NewList() returns nil.
func NewList(vals ...int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, v := range vals {
		tail.Next = &ListNode{Val: v}
		tail = tail.Next
	}
	return dummy.Next
}

// ListToSlice flattens a list into a slice. A nil head yields nil.
func ListToSlice(head *ListNode) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}
