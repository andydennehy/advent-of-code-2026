package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/andydennehy/advent-of-code-2026/utils"
)

func main() {
	file, err := os.Open("input.txt")
	utils.Check(err)
	defer file.Close()
	freq := parse(file)
	fmt.Println(part1(freq))
	fmt.Println(part2(freq))
}

func parse(r io.Reader) map[string]int {
	scanner := bufio.NewScanner(r)
	freq := make(map[string]int)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		freq[line]++
	}
	return freq
}

func part1(freq map[string]int) int {
	sorted := utils.SortKeysByValue(freq, true)
	var result int = 1
	for _, id := range sorted[:3] {
		idInt, err := strconv.Atoi(id)
		utils.Check(err)
		result *= idInt
	}
	return result
}

func part2(freq map[string]int) int {
	sorted := utils.SortKeysByValue(freq, false)
	var result int = 1
	for _, id := range sorted[:3] {
		idInt, err := strconv.Atoi(id)
		utils.Check(err)
		result *= idInt
	}
	return result
}
