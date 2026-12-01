package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

type position3D struct {
	X int
	Y int
	Z int
}
type arg struct {
	boxes []position3D
}

var input arg

func loadFile(f string) {
	file, _ := os.Open(f)
	buff := bufio.NewReader(file)
	lines := utils.ReaderToLines(buff)
	for _, l := range lines {
		x, y, z := 0, 0, 0
		fmt.Sscanf(strings.TrimSpace(l), "%d,%d,%d", &x, &y, &z)
		input.boxes = append(input.boxes, position3D{x, y, z})
	}
}
