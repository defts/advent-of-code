package main

import (
	"fmt"

	"github.com/defts/advent-of-code/utils"
	"github.com/samber/lo"
)

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0

	remaining := map[int]bool{}
	for light := range input.links {
		remaining[light] = true
	}

	for len(remaining) > 1 {
		var edge []int
		for light := range remaining {
			neighbours := lo.CountBy(input.links[light], func(other int) bool { return remaining[other] })
			if neighbours < 4 {
				edge = append(edge, light)
			}
		}
		for _, light := range edge {
			delete(remaining, light)
		}
	}

	for light := range remaining {
		res = light
	}

	return res
}

type anchor struct {
	light int
	at    utils.Position
}

func layout(links map[int][]int) map[int]utils.Position {
	neighbours := func(light int) []int { return links[light] }

	a, _ := lo.FindKeyBy(links, func(_ int, others []int) bool { return len(others) == 2 })
	fromA := utils.Distances(a, neighbours)
	side := lo.Max(lo.Values(fromA)) / 2

	b, _ := lo.FindKeyBy(fromA, func(light, d int) bool { return d == side && len(links[light]) == 2 })
	fromB := utils.Distances(b, neighbours)

	pos := map[int]utils.Position{}
	for light := range links {
		da, db := fromA[light], fromB[light]
		pos[light] = utils.NewPosition((da-db+side)/2, (da+db-side)/2)
	}
	return pos
}

func locate(input arg, anchors []anchor, light int) utils.Position {
	pos := layout(input.links)

	for _, turn := range utils.Orientations() {
		first := turn(pos[anchors[0].light])
		dr, dc := anchors[0].at.RowDiff(first), anchors[0].at.ColDiff(first)
		place := func(light int) utils.Position { return turn(pos[light]).Delta(dr, dc) }

		fits := true
		for _, a := range anchors[1:] {
			if place(a.light) != a.at {
				fits = false
				break
			}
		}
		if fits {
			return place(light)
		}
	}

	panic("no orientation puts every anchor at its position")
}

func part2(input arg) string {
	defer utils.Timer("part2")()

	p := locate(input, []anchor{
		{1, utils.NewPosition(47, 30)},
		{2, utils.NewPosition(29, 59)},
		{3, utils.NewPosition(56, 35)},
	}, 2026)

	return fmt.Sprintf("%d,%d", p.Row, p.Col)
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
