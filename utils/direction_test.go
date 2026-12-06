package utils

import "testing"

func TestDirection_Turn(t *testing.T) {
	tests := []struct {
		d    Direction
		turn Direction
		res  Direction
	}{
		{Up, Right, Right},
		{Right, Right, Down},
		{Down, Right, Left},
		{Left, Right, Up},
		{Up, Left, Left},
		{Left, Left, Down},
		{Down, Left, Right},
		{Right, Left, Up},
		{UpRight, Right, DownRight},
		{DownRight, Right, DownLeft},
		{DownLeft, Right, UpLeft},
		{UpLeft, Right, UpRight},
		{UpRight, Left, UpLeft},
		{UpLeft, Left, DownLeft},
	}
	for _, tt := range tests {
		t.Run(tt.d.String()+" turns "+tt.turn.String(), func(t *testing.T) {
			if got := tt.d.Turn(tt.turn); got != tt.res {
				t.Errorf("Turn() = %v, want %v", got, tt.res)
			}
		})
	}
}
