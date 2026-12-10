package grind

// Definition for singly-linked list.
type CycleNode struct {
	Val  int
	Next *CycleNode
}

// Love this simple algo
// if there is a fast
func hasCycle(head *CycleNode) bool {
	slow, fast := head, head
	for fast != nil && slow != nil {
		slow = slow.Next

		if fast.Next == nil || fast.Next.Next == nil {
			return false
		}
		fast = fast.Next.Next

		if slow == fast {
			return true
		}
	}
	return false
}
