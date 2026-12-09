package main

import (
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input   string
		program string
		want    int
	}{
		{"roygbv", "roygbv", 11},
		{"roygbv", "vbgyor", 30},
		{"roygbv", "vvvvvv", 35},
	}
	for _, test := range tests {
		got := part1(test.input, test.program)
		if got != test.want {
			t.Errorf("part1 = %d, want %d", got, test.want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, test := range tests {
		if got := part2("roygbv", test.program); got != test.want {
			t.Errorf("part2(%q) = %d, want %d", test.program, got, test.want)
		}
	}
}
