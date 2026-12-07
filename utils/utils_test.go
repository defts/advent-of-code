package utils

import "testing"

func TestGCD(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		res    int
	}{
		{"two", []int{12, 18}, 6},
		{"many", []int{12, 18, 8}, 2},
		{"negative", []int{-4, 6}, 2},
		{"zero", []int{0, 5}, 5},
		{"all zero", []int{0, 0}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GCD(tt.values...); got != tt.res {
				t.Errorf("GCD() = %v, want %v", got, tt.res)
			}
		})
	}
}
