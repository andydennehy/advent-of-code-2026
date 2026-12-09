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
	program := parse(file)
	fmt.Println(part1("roygbv", program))
	fmt.Println(part2("roygbv", program))
}

func parse(r io.Reader) string {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		return scanner.Text()
	}
	return ""
}

func part1(input string, program string) int {
	dist := 0
	ptr := 0
	inputLength := len(input)
	for _, instruction := range program {
		nextPos := strings.IndexRune(input, instruction)
		step := (nextPos - ptr + inputLength) % inputLength
		if step == 0 {
			step = inputLength
		}
		dist += step
		ptr = nextPos
	}
	return dist
}

func part2(input string, program string) int {
	counts := make(map[rune]int)
	// Remaining counts of each color that can be used
	for _, color := range program {
		counts[color]++
	}

	colors := []rune(input)
	n := len(colors)
	dist, current := 0, 0
	for offset := 0; offset < n; offset++ {
		next := (n - offset) % n
		count := counts[colors[next]]
		if count == 0 {
			continue
		}
		step := (next - current + n) % n
		if step == 0 {
			step = n
		}
		dist += step + (count-1)*n
		current = next
	}
	return dist
}
