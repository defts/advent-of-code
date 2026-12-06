package utils

import "testing"

func TestNewPosition(t *testing.T) {
	if got := NewPosition(1, 2); got != (Position{Row: 1, Col: 2}) {
		t.Errorf("NewPosition() = %v, want %v", got, Position{Row: 1, Col: 2})
	}
}

func TestPosition_Turn(t *testing.T) {
	up := NewPosition(-1, 0)
	tests := []struct {
		name string
		p    Position
		turn Direction
		res  Position
	}{
		{"up turns right", up, Right, NewPosition(0, 1)},
		{"up turns left", up, Left, NewPosition(0, -1)},
		{"any turns right", NewPosition(1, 2), Right, NewPosition(2, -1)},
		{"any turns left", NewPosition(1, 2), Left, NewPosition(-2, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.Turn(tt.turn); got != tt.res {
				t.Errorf("Turn() = %v, want %v", got, tt.res)
			}
		})
	}
}

func TestPosition_Mirror(t *testing.T) {
	if got := NewPosition(1, 2).Mirror(); got != NewPosition(1, -2) {
		t.Errorf("Mirror() = %v, want %v", got, NewPosition(1, -2))
	}
}

func TestOrientations(t *testing.T) {
	p := NewPosition(1, 2)
	seen := map[Position]bool{}
	for _, orient := range Orientations() {
		seen[orient(p)] = true
	}
	if len(seen) != 8 {
		t.Errorf("Orientations() gives %d distinct positions, want 8: %v", len(seen), seen)
	}
	if got := Orientations()[0](p); got != p {
		t.Errorf("Orientations()[0] = %v, want identity %v", got, p)
	}
}
