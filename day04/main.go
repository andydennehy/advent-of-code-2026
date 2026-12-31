package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/andydennehy/advent-of-code-2026/utils"
)

func main() {
	file, err := os.Open("input.txt")
	utils.Check(err)
	defer file.Close()
	input := parse(file)
	fmt.Println(part1(input))
	file.Seek(0, io.SeekStart)
	input = parse(file)
	fmt.Println(part2(input))
}

func parse(r io.Reader) *bufio.Scanner {
	scanner := bufio.NewScanner(r)
	return scanner
}

func minimalInstructionLength(s string) int {
candidate:
	// k = window size
	// i = starting index of the window
	// j = current index in the window
	// color = color of the current pixel
	for k := 1; k < len(s); k++ {
		for i := 0; i < k; i++ {
			var color byte
			for j := i; j < len(s); j += k {
				if s[j] == '?' {
					continue
				}
				if color != 0 && s[j] != color {
					continue candidate
				}
				color = s[j]
			}
		}
		return k
	}
	return len(s)
}

func part1(input *bufio.Scanner) int {
	result := 0
	for input.Scan() {
		result += minimalInstructionLength(input.Text())
	}
	utils.Check(input.Err())
	return result
}

func part2(input *bufio.Scanner) int {
	var barcode strings.Builder
	for input.Scan() {
		barcode.WriteString(input.Text())
	}
	utils.Check(input.Err())
	return minimalInstructionLength(barcode.String())
}
