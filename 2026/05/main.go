package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

func parseButton(s string) func(int) int {
	s = strings.Trim(s, "[]")
	switch {
	case s == "oct":
		return func(v int) int { return utils.MustParseInt(strconv.FormatInt(int64(v), 8)) }
	case s == "bksp":
		return func(v int) int { return v / 10 }
	case strings.HasPrefix(s, "*"):
		a := utils.MustParseInt(s[1:])
		return func(v int) int { return v * a }
	case strings.HasPrefix(s, "/"):
		a := utils.MustParseInt(s[1:])
		return func(v int) int { return v / a }
	case strings.Contains(s, "->"):
		from, to, _ := strings.Cut(s, "->")
		return func(v int) int { return utils.MustParseInt(strings.ReplaceAll(strconv.Itoa(v), from, to)) }
	default:
		return func(v int) int {
			if v == 0 {
				return utils.MustParseInt(s)
			}
			return utils.MustParseInt(strconv.Itoa(v) + s)
		}
	}
}

func reachable(input arg, presses, maxValue int) map[int]bool {
	var buttons []func(int) int
	for _, b := range strings.Fields(strings.Join(input.input, " ")) {
		buttons = append(buttons, parseButton(b))
	}

	seen := map[int]bool{0: true}
	current := []int{0}
	for i := 0; i < presses && len(current) > 0; i++ {
		var next []int
		for _, v := range current {
			for _, press := range buttons {
				if w := press(v); w <= maxValue && !seen[w] {
					seen[w] = true
					next = append(next, w)
				}
			}
		}
		current = next
	}

	return seen
}

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0

	for v := range reachable(input, 3, math.MaxInt) {
		res += v
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 0

	for v := range reachable(input, math.MaxInt, 9999) {
		res += v
	}

	return res
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
