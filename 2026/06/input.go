package main

import (
	"bufio"
	"os"
	"strings"

	"github.com/defts/advent-of-code/utils"
)

type arg struct {
	// links holds the lights wired to each light, in both directions.
	links map[int][]int
}

var input arg

func loadFile(f string) {
	file, _ := os.Open(f)
	buff := bufio.NewReader(file)
	lines := utils.ReaderToLines(buff)
	input.links = map[int][]int{}
	separators := strings.NewReplacer("-", " ", ",", " ")
	for _, l := range lines {
		if l == "" {
			continue
		}
		ids := utils.StringToIntArray(separators.Replace(l))
		for _, other := range ids[1:] {
			input.links[ids[0]] = append(input.links[ids[0]], other)
			input.links[other] = append(input.links[other], ids[0])
		}
	}
}
