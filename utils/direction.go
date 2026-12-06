package utils

// Direction enum
type Direction int

const (
	NotSet Direction = iota
	Up
	UpRight
	Right
	DownRight
	Down
	DownLeft
	Left
	UpLeft
)

func (d Direction) String() string {
	return [...]string{"NotSet", "Up", "UpRight", "Right", "DownRight", "Down", "DownLeft", "Left", "UpLeft"}[d]
}

func GetAllDirections() []Direction {
	return []Direction{Up, UpRight, Right, DownRight, Down, DownLeft, Left, UpLeft}
}

func GetAllCartesianDirection() []Direction {
	return []Direction{Up, Right, Down, Left}
}

func (d Direction) Turn(turn Direction) Direction {
	if turn != Left && turn != Right {
		panic("should be left or right")
	}
	if d == NotSet {
		panic("not handled")
	}

	steps := Direction(2)
	if turn == Left {
		steps = 6
	}
	return (d-1+steps)%8 + 1
}
