package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/andydennehy/advent-of-code-2026/utils"
)

func main() {
	file, err := os.Open("input.txt")
	utils.Check(err)
	defer file.Close()
	input := parse(file)
	fmt.Println(part1(input))
	fmt.Println(part2(input))
}

func parseButton(s string) func(int) int {
	s = strings.Trim(s, "[]")
	if from, to, ok := strings.Cut(s, "->"); ok {
		return func(v int) int {
			return utils.Atoi(strings.ReplaceAll(strconv.Itoa(v), from, to))
		}
	}
	switch {
	case s == "oct":
		return func(v int) int { return utils.Atoi(strconv.FormatInt(int64(v), 8)) }
	case s == "bksp":
		return func(v int) int { return v / 10 }
	case s[0] == '*':
		n := utils.Atoi(s[1:])
		return func(v int) int { return v * n }
	case s[0] == '/':
		n := utils.Atoi(s[1:])
		return func(v int) int { return v / n }
	default:
		return func(v int) int { return utils.Atoi(strconv.Itoa(v) + s) }
	}
}

func parse(r io.Reader) []func(int) int {
	scanner := bufio.NewScanner(r)
	scanner.Scan()
	utils.Check(scanner.Err())
	buttonStrings := strings.Fields(scanner.Text())
	buttons := make([]func(int) int, len(buttonStrings))
	for i, s := range buttonStrings {
		buttons[i] = parseButton(s)
	}
	return buttons
}

func part1(input []func(int) int) int {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for range 3 {
		var next []int
		for _, v := range frontier {
			for _, press := range input {
				if w := press(v); !seen[w] {
					seen[w] = true
					next = append(next, w)
				}
			}
		}
		frontier = next
	}
	sum := 0
	for key := range seen {
		sum += key
	}
	return sum
}

func part2(input []func(int) int) int {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for true {
		var next []int
		for _, v := range frontier {
			for _, press := range input {
				w := press(v)
				wLength := len(strconv.Itoa(w))
				if !seen[w] && wLength < 5 {
					seen[w] = true
					next = append(next, w)
				}
			}
		}
		if slices.Equal(frontier, next) {
			break
		}
		frontier = next
	}
	sum := 0
	for key := range seen {
		sum += key
	}
	return sum
}
