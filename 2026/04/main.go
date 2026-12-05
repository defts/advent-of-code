package main

import (
	"fmt"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

func minInstructions(barcode string) int {
	for p := 1; p < len(barcode); p++ {
		if fitsPeriod(barcode, p) {
			return p
		}
	}
	return len(barcode)
}

func fitsPeriod(barcode string, p int) bool {
	instructions := make([]byte, p)
	for i := 0; i < len(barcode); i++ {
		c := barcode[i]
		if c == '?' {
			continue
		}
		if instructions[i%p] == 0 {
			instructions[i%p] = c
		} else if instructions[i%p] != c {
			return false
		}
	}
	return true
}

func part1(input arg) int {
	defer utils.Timer("part1")()
	res := 0

	for _, barcode := range input.input {
		res += minInstructions(barcode)
	}

	return res
}

func part2(input arg) int {
	defer utils.Timer("part2")()

	return minInstructions(strings.Join(input.input, ""))
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
