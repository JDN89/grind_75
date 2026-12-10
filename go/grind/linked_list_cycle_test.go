package grind

import "testing"

func cycleList(values []int, pos int) *CycleNode {
	nodes := make([]*CycleNode, len(values))
	for i, value := range values {
		nodes[i] = &CycleNode{Val: value}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}

	if pos >= 0 && len(nodes) > 0 {
		nodes[len(nodes)-1].Next = nodes[pos]
	}

	if len(nodes) == 0 {
		return nil
	}
	return nodes[0]
}

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		pos    int
		want   bool
	}{
		{
			name:   "tail connects to node at index 1",
			values: []int{3, 2, 0, -4},
			pos:    1,
			want:   true,
		},
		{
			name:   "tail connects to head",
			values: []int{1, 2},
			pos:    0,
			want:   true,
		},
		{
			name:   "no cycle",
			values: []int{1},
			pos:    -1,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := cycleList(tt.values, tt.pos)
			if got := hasCycle(head); got != tt.want {
				t.Errorf("hasCycle() = %t, want %t", got, tt.want)
			}
		})
	}
}
