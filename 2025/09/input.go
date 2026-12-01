package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

type arg struct {
	grid utils.Grid[rune]
}

var input arg

func loadFile(f string) {
	file, _ := os.Open(f)
	buff := bufio.NewReader(file)
	lines := utils.ReaderToLines(buff)
	g := make([][]rune, len(lines))
	poss := []utils.Position{}
	maxCol := 0
	for _, l := range lines {
		a, b := 0, 0
		fmt.Sscanf(strings.TrimSpace(l), "%d,%d", &a, &b)
		p := utils.Position{Col: a, Row: b}
		poss = append(poss, p)
		if a > maxCol {
			maxCol = a
		}
	}
	for i := range lines {
		g[i] = make([]rune, maxCol+1)
	}
	input.grid = utils.NewGrid(g)
	for p := range input.grid.Nodes {
		input.grid.Nodes[p] = '.'
	}
	for _, p := range poss {
		input.grid.Nodes[p] = '#'
	}
}
