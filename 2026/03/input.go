package main

import (
	"bufio"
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
	input.grid = utils.NewGridFromString(strings.Join(lines, "\n"))
}
