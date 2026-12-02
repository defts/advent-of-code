package main

import (
	"bufio"
	"os"

	"github.com/defts/advent-of-code/utils"
)

type arg struct {
	pattern string
	input   string
}

var input arg

func loadFile(f string) {
	input.pattern = "roygbv"
	file, _ := os.Open(f)
	buff := bufio.NewReader(file)
	lines := utils.ReaderToLines(buff)
	input.input = lines[0]
}
