package main

import (
	"testing"

	"github.com/defts/advent-of-code/utils"
)

func Test_part1(t *testing.T) {
	loadFile("test.txt")
	res := "10185,13797"
	if got := part1(input); got != res {
		t.Errorf("part1() = %v, want %v", got, res)
	}
}

func Test_part2(t *testing.T) {
	loadFile("test2.txt")
	res := "7,3"
	if got := part2(input); got != res {
		t.Errorf("part2() = %v, want %v", got, res)
	}
}

func Test_solve(t *testing.T) {
	tests := []struct {
		file  string
		name  string
		res   utils.Position
		known bool
	}{
		{"test.txt", "B", utils.NewPosition(10623, 13546), true},
		{"test.txt", "D", utils.NewPosition(10501, 13717), true},
		{"test.txt", "C", utils.NewPosition(10410, 13777), true},
		{"test.txt", "G", utils.Position{}, false},
		{"test2.txt", "P", utils.NewPosition(6, 4), true},
		{"test2.txt", "U", utils.NewPosition(8, 2), true},
		{"test2.txt", "Q", utils.NewPosition(5, 5), true},
		{"test2.txt", "G", utils.Position{}, false},
		{"test2.txt", "R", utils.Position{}, false}, // halfway between 4,6 and 5,5
	}
	for _, tt := range tests {
		t.Run(tt.file+" "+tt.name, func(t *testing.T) {
			loadFile(tt.file)
			got, known := solve(input.locations)[tt.name]
			if known != tt.known || got != tt.res {
				t.Errorf("solve()[%s] = %v (known %v), want %v (known %v)", tt.name, got, known, tt.res, tt.known)
			}
		})
	}
}
