package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{`#####
#####
#####
#####
#####`, 30},
		{`#...#
.....
..#.#
.....
#.#.#`, 2},
	}
	for _, test := range tests {
		parsed, size := parse(strings.NewReader(test.input))
		got := part1(parsed, size)
		if got != test.want {
			t.Errorf("part1 = %d, want %d", got, test.want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#...#
.....
.....
.....
#...#`, 1},
		{`.#...
....#
.....
#....
...#.`, 1},
		{`..#..
.....
#...#
.....
..#..`, 1},
		{`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
	}
	for _, test := range tests {
		parsed, size := parse(strings.NewReader(test.input))
		got := part2(parsed, size)
		if got != test.want {
			t.Errorf("part2 = %d, want %d", got, test.want)
		}
	}
}
