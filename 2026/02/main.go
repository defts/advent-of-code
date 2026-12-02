package main

import (
	"fmt"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0

	n := len(input.pattern)
	pos := 0
	for _, c := range input.input {
		target := strings.IndexRune(input.pattern, c)
		d := (target - pos + n) % n
		if d == 0 {
			d = n
		}
		res += d
		pos = target
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 0

	n := len(input.pattern)
	counts := make([]int, n)
	for _, c := range input.input {
		counts[strings.IndexRune(input.pattern, c)]++
	}

	pos := 0
	for range input.input {
		for d := n; d > 0; d-- {
			target := (pos + d) % n
			if counts[target] > 0 {
				counts[target]--
				res += d
				pos = target
				break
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
