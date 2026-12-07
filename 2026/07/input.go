package main

import (
	"bufio"
	"os"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

type definition struct {
	offset utils.Position
	refs   []string
}

type arg struct {
	locations map[string][]definition
}

var input arg

func loadFile(f string) {
	file, _ := os.Open(f)
	buff := bufio.NewReader(file)
	lines := utils.ReaderToLines(buff)
	input.locations = map[string][]definition{}
	coords := func(s string) utils.Position {
		xy := utils.StringToIntArray(strings.ReplaceAll(s, ",", " "))
		return utils.NewPosition(xy[0], xy[1])
	}
	for _, l := range lines {
		w := strings.Fields(l)
		if len(w) == 0 {
			continue
		}
		var d definition
		switch w[2] {
		case "at": // X is at x,y
			d.offset = coords(w[3])
		case "between": // X is between Y and Z
			d.refs = []string{w[3], w[5]}
		default: // X is dx,dy from Y
			d.offset = coords(w[2])
			d.refs = []string{w[4]}
		}
		input.locations[w[0]] = append(input.locations[w[0]], d)
	}
}
