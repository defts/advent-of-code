package main

import (
	"testing"

	"github.com/defts/advent-of-code/utils"
)

func Test_part1(t *testing.T) {
	loadFile("test.txt")
	res := 6
	if got := part1(input); got != res {
		t.Errorf("part1() = %v, want %v", got, res)
	}
}

func wiredGrid(grid [][]int) arg {
	links := map[int][]int{}
	wire := func(a, b int) {
		links[a] = append(links[a], b)
		links[b] = append(links[b], a)
	}
	for r, row := range grid {
		for c, id := range row {
			if c+1 < len(row) {
				wire(id, row[c+1])
			}
			if r+1 < len(grid) {
				wire(id, grid[r+1][c])
			}
		}
	}
	return arg{links: links}
}

var shuffled = wiredGrid([][]int{
	{13, 22, 5, 18, 1},
	{7, 24, 11, 3, 20},
	{16, 2, 25, 9, 14},
	{10, 19, 6, 21, 8},
	{23, 4, 17, 12, 15},
})

func Test_part1_layers(t *testing.T) {
	res := 25
	if got := part1(shuffled); got != res {
		t.Errorf("part1() = %v, want %v", got, res)
	}
}

func Test_locate(t *testing.T) {
	loadFile("test.txt")
	tests := []struct {
		name    string
		input   arg
		anchors []anchor
		light   int
		res     utils.Position
	}{
		{"example", input, []anchor{
			{1, utils.NewPosition(11, 20)},
			{2, utils.NewPosition(10, 22)},
			{3, utils.NewPosition(12, 20)},
		}, 7, utils.NewPosition(12, 22)},
		{"rotated", shuffled, []anchor{
			{1, utils.NewPosition(100, 54)},
			{2, utils.NewPosition(98, 51)},
			{3, utils.NewPosition(99, 53)},
		}, 23, utils.NewPosition(96, 50)},
		{"flipped", shuffled, []anchor{
			{1, utils.NewPosition(10, 24)},
			{2, utils.NewPosition(12, 21)},
			{3, utils.NewPosition(11, 23)},
		}, 15, utils.NewPosition(14, 24)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := locate(tt.input, tt.anchors, tt.light); got != tt.res {
				t.Errorf("locate() = %v, want %v", got, tt.res)
			}
		})
	}
}
