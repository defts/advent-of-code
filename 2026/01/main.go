package main

import (
	"fmt"
	"slices"

	"github.com/defts/advent-of-code/utils"
)

func idsByCount(input arg) []int {
	counts := map[int]int{}
	for _, line := range input.input {
		if line == "" {
			continue
		}
		counts[utils.MustParseInt(line)]++
	}

	var ids []int
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return a - b
	})

	return ids
}

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 1

	for _, id := range idsByCount(input)[:3] {
		res *= id
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 1

	ids := idsByCount(input)
	for _, id := range ids[len(ids)-3:] {
		res *= id
	}

	return res
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
