package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	loadFile("test.txt")
	res := 16
	if got := part1(input); got != res {
		t.Errorf("part1() = %v, want %v", got, res)
	}
}

func Test_minInstructions(t *testing.T) {
	tests := []struct {
		barcode string
		res     int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, tt := range tests {
		t.Run(tt.barcode, func(t *testing.T) {
			if got := minInstructions(tt.barcode); got != tt.res {
				t.Errorf("minInstructions() = %v, want %v", got, tt.res)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	loadFile("test2.txt")
	res := 16
	if got := part2(input); got != res {
		t.Errorf("part2() = %v, want %v", got, res)
	}
}
