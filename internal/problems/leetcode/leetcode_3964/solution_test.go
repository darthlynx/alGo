package leetcode3964

import "testing"

func TestMinLights(t *testing.T) {
	tests := []struct {
		name   string
		lights []int
		want   int
	}{
		{
			name:   "example one with no working bulbs",
			lights: []int{0, 0, 0, 0},
			want:   2,
		},
		{
			name:   "example two with only the first position dark",
			lights: []int{0, 0, 0, 2, 0},
			want:   1,
		},
		{
			name:   "single dark position",
			lights: []int{0},
			want:   1,
		},
		{
			name:   "single working bulb",
			lights: []int{1},
			want:   0,
		},
		{
			name:   "maximum radius extends beyond both road boundaries",
			lights: []int{0, 5, 0, 0, 0},
			want:   0,
		},
		{
			name:   "overlapping bulbs leave dark positions at both ends",
			lights: []int{0, 0, 1, 0, 1, 0, 0, 0},
			want:   2,
		},
		{
			name:   "three dark positions between illuminated ends",
			lights: []int{1, 0, 0, 0, 0, 0, 1},
			want:   1,
		},
		{
			name:   "maximum road length with no working bulbs",
			lights: make([]int, 100000),
			want:   33334,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minLights(tt.lights); got != tt.want {
				t.Errorf("minLights() = %v, want %v", got, tt.want)
			}
		})
	}
}
