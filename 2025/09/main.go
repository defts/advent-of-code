package main

import (
	"fmt"

	"github.com/defts/advent-of-code/utils"
)

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0
	p1, p2 := utils.Position{}, utils.Position{}
	for p, v := range input.grid.Nodes {
		if v == '#' {
			p1 = p
			p2 = p
			break
		}
	}
	for i, p := range input.grid.Nodes {
		var width, height uint64
		if p1.x > p2.x {
			width = uint64(p1.x-p2.x) + 1
		} else {
			width = uint64(p2.x-p1.x) + 1
		}

		if p1.y > p2.y {
			height = uint64(p1.y-p2.y) + 1
		} else {
			height = uint64(p2.y-p1.y) + 1
		}

		area := width * height
		if area > maxArea {
			maxArea = area
		}
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 0

	return res
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
