package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`, `6`},
	}
	for _, test := range tests {
		got := part1(parse(strings.NewReader(test.input)))
		if got != test.want {
			t.Errorf("part1 = %s, want %s", got, test.want)
		}
	}
}

func TestPart2(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	anchors := map[string]Point{
		"1": {11, 20},
		"2": {10, 22},
		"3": {12, 20},
	}

	// "7" is the light the example asks about
	got := part2(parse(strings.NewReader(input)), anchors, "7")
	if want := "12,22"; got != want {
		t.Errorf("part2 = %q, want %q", got, want)
	}
}
