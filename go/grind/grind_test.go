package grind

import (
	"reflect"
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{name: "example", nums: []int{2, 7, 11, 15}, target: 9, want: []int{0, 1}},
		{name: "duplicate values", nums: []int{3, 3}, target: 6, want: []int{0, 1}},
		{name: "negative values", nums: []int{-3, 4, 3, 90}, target: 0, want: []int{0, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TwoSum(tt.nums, tt.target); !slices.Equal(got, tt.want) {
				t.Errorf("TwoSum(%v, %d) = %v, want %v", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "", want: true},
		{input: "()[]{}", want: true},
		{input: "([])", want: true},
		{input: "(]", want: false},
		{input: "([)]", want: false},
		{input: "(", want: false},
		{input: ")", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := IsValid(tt.input); got != tt.want {
				t.Errorf("IsValid(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func listFromSlice(values []int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, value := range values {
		tail.Next = &ListNode{Val: value}
		tail = tail.Next
	}
	return dummy.Next
}

func listToSlice(head *ListNode) []int {
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Val)
	}
	return values
}

func TestMergeTwoLists(t *testing.T) {
	tests := []struct {
		name  string
		left  []int
		right []int
		want  []int
	}{
		{name: "interleaved", left: []int{1, 2, 4}, right: []int{1, 3, 4}, want: []int{1, 1, 2, 3, 4, 4}},
		{name: "both empty"},
		{name: "left empty", right: []int{0}, want: []int{0}},
		{name: "right empty", left: []int{1, 2}, want: []int{1, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeTwoLists(listFromSlice(tt.left), listFromSlice(tt.right))
			if values := listToSlice(got); !slices.Equal(values, tt.want) {
				t.Errorf("MergeTwoLists(%v, %v) = %v, want %v", tt.left, tt.right, values, tt.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "A man, a plan, a canal: Panama", want: true},
		{input: "race a car", want: false},
		{input: " ", want: true},
		{input: "été", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := IsPalindrome(tt.input); got != tt.want {
				t.Errorf("IsPalindrome(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		s, other string
		want     bool
	}{
		{s: "anagram", other: "nagaram", want: true},
		{s: "rat", other: "car", want: false},
		{s: "a", other: "ab", want: false},
		{s: "éa", other: "aé", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.s+"_"+tt.other, func(t *testing.T) {
			if got := isAnagram(tt.s, tt.other); got != tt.want {
				t.Errorf("isAnagram(%q, %q) = %t, want %t", tt.s, tt.other, got, tt.want)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "middle", nums: []int{-1, 0, 3, 5, 9, 12}, target: 9, want: 4},
		{name: "missing", nums: []int{-1, 0, 3, 5, 9, 12}, target: 2, want: -1},
		{name: "empty", target: 2, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := search(tt.nums, tt.target); got != tt.want {
				t.Errorf("search(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "profitable", prices: []int{7, 1, 5, 3, 6, 4}, want: 5},
		{name: "no profit", prices: []int{7, 6, 4, 3, 1}, want: 0},
		{name: "empty", want: 0},
		{name: "one price", prices: []int{4}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxProfit(tt.prices); got != tt.want {
				t.Errorf("maxProfit(%v) = %d, want %d", tt.prices, got, tt.want)
			}
		})
	}
}

func TestFloodFill(t *testing.T) {
	tests := []struct {
		name  string
		image [][]int
		sr    int
		sc    int
		color int
		want  [][]int
	}{
		{
			name:  "fills connected region",
			image: [][]int{{1, 1, 1}, {1, 1, 0}, {1, 0, 1}},
			sr:    1, sc: 1, color: 2,
			want: [][]int{{2, 2, 2}, {2, 2, 0}, {2, 0, 1}},
		},
		{
			name:  "same color",
			image: [][]int{{0, 0}, {0, 1}},
			sr:    0, sc: 0, color: 0,
			want: [][]int{{0, 0}, {0, 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := floodFill(tt.image, tt.sr, tt.sc, tt.color)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("floodFill() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInvertTree(t *testing.T) {
	root := &TreeNode{
		Val: 4,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 1},
			Right: &TreeNode{Val: 3},
		},
		Right: &TreeNode{
			Val:   7,
			Left:  &TreeNode{Val: 6},
			Right: &TreeNode{Val: 9},
		},
	}

	got := invertTree(root)
	if got != root {
		t.Fatal("invertTree should return the original root")
	}
	if got.Left.Val != 7 || got.Right.Val != 2 ||
		got.Left.Left.Val != 9 || got.Left.Right.Val != 6 ||
		got.Right.Left.Val != 3 || got.Right.Right.Val != 1 {
		t.Fatalf("tree was not inverted as expected: %#v", got)
	}
	if invertTree(nil) != nil {
		t.Fatal("invertTree(nil) should return nil")
	}
}

func TestIsBalanced(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want bool
	}{
		{name: "empty", want: true},
		{name: "single node", root: &TreeNode{Val: 1}, want: true},
		{
			name: "balanced",
			root: &TreeNode{
				Val:   1,
				Left:  &TreeNode{Val: 2, Left: &TreeNode{Val: 4}},
				Right: &TreeNode{Val: 3},
			},
			want: true,
		},
		{
			name: "unbalanced",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{
						Val:  3,
						Left: &TreeNode{Val: 4},
					},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBalanced(tt.root); got != tt.want {
				t.Errorf("isBalanced() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestLowestCommonAncestor(t *testing.T) {
	root := &TreeNode{Val: 3}
	root.Left = &TreeNode{Val: 5}
	root.Right = &TreeNode{Val: 1}
	root.Left.Left = &TreeNode{Val: 6}
	root.Left.Right = &TreeNode{Val: 2}
	root.Left.Right.Left = &TreeNode{Val: 7}
	root.Left.Right.Right = &TreeNode{Val: 4}
	root.Right.Left = &TreeNode{Val: 0}
	root.Right.Right = &TreeNode{Val: 8}

	tests := []struct {
		name string
		p, q *TreeNode
		want *TreeNode
	}{
		{name: "nodes on opposite sides", p: root.Left, q: root.Right, want: root},
		{name: "ancestor and descendant", p: root.Left, q: root.Left.Right.Right, want: root.Left},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lowestCommonAncestor(root, tt.p, tt.q); got != tt.want {
				t.Errorf("lowestCommonAncestor() = %v, want %v", got, tt.want)
			}
		})
	}
}
