package main

import (
	"fmt"

	"github.com/defts/advent-of-code/utils"
)

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0

	g := input.grid
	isTree := func(row, col int) bool {
		return g.Nodes[utils.Position{Row: row, Col: col}] == '#'
	}

	// Each square is counted once, from its top side: a pair of trees on the
	// same row, k apart, with two trees k rows below them.
	for row := 0; row < g.Rows; row++ {
		var cols []int
		for col := 0; col < g.Cols; col++ {
			if isTree(row, col) {
				cols = append(cols, col)
			}
		}
		for i, left := range cols {
			for _, right := range cols[i+1:] {
				k := right - left
				if isTree(row+k, left) && isTree(row+k, right) {
					res++
				}
			}
		}
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 0

	g := input.grid
	isTree := func(p utils.Position) bool {
		return g.Nodes[p] == '#'
	}

	var trees []utils.Position
	for p, v := range g.Nodes {
		if v == '#' {
			trees = append(trees, p)
		}
	}

	// A square is a corner a and a side d = b-a; the two other corners are
	// found by turning d a quarter. Of the four sides of a square walked in
	// the same direction, exactly one has dr > 0 and dc >= 0: keep only that
	// one so each square is counted once.
	for _, a := range trees {
		for _, b := range trees {
			dr, dc := b.RowDiff(a), b.ColDiff(a)
			if dr <= 0 || dc < 0 {
				continue
			}
			if isTree(b.Delta(-dc, dr)) && isTree(a.Delta(-dc, dr)) {
				res++
			}
		}
	}

	return res
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
