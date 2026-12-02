package main

import (
	"testing"
)

func Test_part1_examples(t *testing.T) {
	tests := []struct {
		program string
		res     int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := part1(arg{pattern: "roygbv", input: tt.program}); got != tt.res {
				t.Errorf("part1() = %v, want %v", got, tt.res)
			}
		})
	}
}

func Test_part2_examples(t *testing.T) {
	tests := []struct {
		program string
		res     int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := part2(arg{pattern: "roygbv", input: tt.program}); got != tt.res {
				t.Errorf("part2() = %v, want %v", got, tt.res)
			}
		})
	}
}
