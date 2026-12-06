package utils

import "math"

type Position struct {
	Row int
	Col int
}

func NewPosition(row, col int) Position {
	return Position{Row: row, Col: col}
}

func (p Position) InBounds(t [][]int) bool {
	return p.Row >= 0 && p.Col >= 0 && p.Row < len(t) && p.Col < len(t)
}

func (p Position) Delta(row, col int) Position {
	return NewPosition(p.Row+row, p.Col+col)
}

func (p Position) Move(direction Direction, moves int) Position {
	switch direction {
	case Up:
		return p.Delta(-moves, 0)
	case UpRight:
		return p.Delta(-moves, moves)
	case Right:
		return p.Delta(0, moves)
	case DownRight:
		return p.Delta(moves, moves)
	case Down:
		return p.Delta(moves, 0)
	case DownLeft:
		return p.Delta(moves, -moves)
	case Left:
		return p.Delta(0, -moves)
	case UpLeft:
		return p.Delta(-moves, -moves)
	}

	return p
}

func (p Position) RowDiff(p2 Position) int {
	return p.Row - p2.Row
}

func (p Position) ColDiff(p2 Position) int {
	return p.Col - p2.Col
}

func (p Position) Turn(turn Direction) Position {
	return Position{}.Move(Down.Turn(turn), p.Row).Move(Right.Turn(turn), p.Col)
}

func (p Position) Mirror() Position {
	return NewPosition(p.Row, -p.Col)
}

func Orientations() []func(Position) Position {
	var res []func(Position) Position
	for _, mirror := range []bool{false, true} {
		for turns := 0; turns < 4; turns++ {
			mirror, turns := mirror, turns
			res = append(res, func(p Position) Position {
				if mirror {
					p = p.Mirror()
				}
				for i := 0; i < turns; i++ {
					p = p.Turn(Right)
				}
				return p
			})
		}
	}
	return res
}

func (p Position) Manhattan(p2 Position) int {
	return int(math.Abs(float64(p.Row-p2.Row)) + math.Abs(float64(p.Col-p2.Col)))
}
