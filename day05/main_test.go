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
		{`[9] [*9] [/2] [1->9] [oct] [bksp]`, 4268},
	}
	for _, test := range tests {
		got := part1(parse(strings.NewReader(test.input)))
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
		{`[9] [*9] [/2] [1->9] [oct] [bksp]`, 35332647},
	}
	for _, test := range tests {
		got := part2(parse(strings.NewReader(test.input)))
		if got != test.want {
			t.Errorf("part2 = %d, want %d", got, test.want)
		}
	}
}
