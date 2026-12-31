package approachb

import "testing"

func TestFindCenter(t *testing.T) {
	tests := []struct {
		name  string
		edges [][]int
		want  int
	}{
		{
			name:  "example one with center two",
			edges: [][]int{{1, 2}, {2, 3}, {4, 2}},
			want:  2,
		},
		{
			name:  "example two with center one",
			edges: [][]int{{1, 2}, {5, 1}, {1, 3}, {1, 4}},
			want:  1,
		},
		{
			name:  "minimum graph with center first in both edges",
			edges: [][]int{{3, 1}, {3, 2}},
			want:  3,
		},
		{
			name:  "minimum graph with center second in both edges",
			edges: [][]int{{1, 3}, {2, 3}},
			want:  3,
		},
		{
			name:  "minimum graph with center first then second",
			edges: [][]int{{2, 3}, {1, 2}},
			want:  2,
		},
		{
			name: "maximum graph with highest label as center",
			edges: func() [][]int {
				const n = 100000
				edges := make([][]int, 0, n-1)
				for leaf := n - 1; leaf >= 1; leaf-- {
					if leaf%2 == 0 {
						edges = append(edges, []int{n, leaf})
					} else {
						edges = append(edges, []int{leaf, n})
					}
				}
				return edges
			}(),
			want: 100000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findCenter(tt.edges); got != tt.want {
				t.Errorf("findCenter() = %v, want %v", got, tt.want)
			}
		})
	}
}
