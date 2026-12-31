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
		{`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`, 16},
	}
	for _, test := range tests {
		got := part1(parse(strings.NewReader(test.input)))
		if got != test.want {
			t.Errorf("part1 = %d, want %d", got, test.want)
		}
	}
}

func TestMinimalInstructionLength(t *testing.T) {
	for _, test := range []struct {
		barcode string
		want    int
	}{
		{"?rv", 2},
		{"rrb", 3},
		{"???", 1},
	} {
		if got := minimalInstructionLength(test.barcode); got != test.want {
			t.Errorf("minimalInstructionLength(%q) = %d, want %d", test.barcode, got, test.want)
		}
	}
}
