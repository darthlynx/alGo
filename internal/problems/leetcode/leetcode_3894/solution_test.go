package leetcode3894

import "testing"

func TestTrafficSignal(t *testing.T) {
	tests := []struct {
		name  string
		timer int
		want  string
	}{
		{
			name:  "example one is red",
			timer: 60,
			want:  "Red",
		},
		{
			name:  "example two is invalid",
			timer: 5,
			want:  "Invalid",
		},
		{
			name:  "minimum timer is green",
			timer: 0,
			want:  "Green",
		},
		{
			name:  "just above green is invalid",
			timer: 1,
			want:  "Invalid",
		},
		{
			name:  "just below orange is invalid",
			timer: 29,
			want:  "Invalid",
		},
		{
			name:  "exactly thirty is orange",
			timer: 30,
			want:  "Orange",
		},
		{
			name:  "first red second",
			timer: 31,
			want:  "Red",
		},
		{
			name:  "last red second",
			timer: 90,
			want:  "Red",
		},
		{
			name:  "just above red is invalid",
			timer: 91,
			want:  "Invalid",
		},
		{
			name:  "maximum timer is invalid",
			timer: 1000,
			want:  "Invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trafficSignal(tt.timer); got != tt.want {
				t.Errorf("trafficSignal() = %v, want %v", got, tt.want)
			}
		})
	}
}
