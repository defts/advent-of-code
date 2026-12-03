package main

import (
	"testing"

	"github.com/defts/advent-of-code/utils"
)

func Test_part1_examples(t *testing.T) {
	tests := []struct {
		name string
		grid string
		res  int
	}{
		{"one corners", "#...# ..... ..... ..... #...#", 1},
		{"one side 3", ".#..# ..... ..... .#..# .....", 1},
		{"one side 1", "..... ..... .##.. .##.. .....", 1},
		{"one hidden", "#.### .##.# ##.## .#.#. .##.#", 1},
		{"two nested", "#..# .##. .##. #..#", 2},
		{"two sharing corner", "#...# ..... ..#.# ..... #.#.#", 2},
		{"two overlapping", "#...#.. ....... ..#...# ....... #...#.. ....... ..#...#", 2},
		{"two small", ".##.. .##.# ..... #.##. ..##.", 2},
		{"five", "#.#.# ..... #.#.# ..... #.#.#", 5},
		{"thirty", "##### ##### ##### ##### #####", 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(arg{grid: utils.NewGridFromString(tt.grid)}); got != tt.res {
				t.Errorf("part1() = %v, want %v", got, tt.res)
			}
		})
	}
}
func Test_part2_examples(t *testing.T) {
	tests := []struct {
		name string
		grid string
		res  int
	}{
		{"one corners", "#...# ..... ..... ..... #...#", 1},
		{"one tilted", ".#... ....# ..... #.... ...#.", 1},
		{"one diamond", "..#.. ..... #...# ..... ..#..", 1},
		{"one large tilted", "....#.. ....... #...... ....... ......# ....... ..#....", 1},
		{"six lattice", "#..#..# ....... ....... #..#..# ....... ....... #..#..#", 6},
		{"six tilted", "..#.... ....#.. .#....# ...#... #....#. ..#.... ....#..", 6},
		{"five", "#.### .##.# ##.## .#.#. .##.#", 5},
		{"full", "####### ####### ####### ####### ####### ####### #######", 196},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(arg{grid: utils.NewGridFromString(tt.grid)}); got != tt.res {
				t.Errorf("part2() = %v, want %v", got, tt.res)
			}
		})
	}
}
