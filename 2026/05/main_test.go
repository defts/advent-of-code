package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	loadFile("test.txt")
	res := 4268
	if got := part1(input); got != res {
		t.Errorf("part1() = %v, want %v", got, res)
	}
}

func Test_parseButton(t *testing.T) {
	tests := []struct {
		button string
		value  int
		res    int
	}{
		{"[3]", 0, 3},
		{"[3]", 3, 33},
		{"[*11]", 0, 0},
		{"[*11]", 123, 1353},
		{"[/7]", 118, 16},
		{"[/7]", 16, 2},
		{"[1->8]", 101, 808},
		{"[0->8]", 0, 8},
		{"[oct]", 123, 173},
		{"[oct]", 173, 255},
		{"[bksp]", 26, 2},
		{"[bksp]", 2, 0},
		{"[bksp]", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.button, func(t *testing.T) {
			if got := parseButton(tt.button)(tt.value); got != tt.res {
				t.Errorf("%s on %d = %v, want %v", tt.button, tt.value, got, tt.res)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	loadFile("test.txt")
	res := 35332647
	if got := part2(input); got != res {
		t.Errorf("part2() = %v, want %v", got, res)
	}
}
