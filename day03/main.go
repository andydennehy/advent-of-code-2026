package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/andydennehy/advent-of-code-2026/utils"
)

type Point struct {
	X int
	Y int
}

func main() {
	file, err := os.Open("input.txt")
	utils.Check(err)
	defer file.Close()
	grid, size := parse(file)
	fmt.Println(part1(grid, size))
	fmt.Println(part2(grid, size))
}

func parse(r io.Reader) (map[Point]bool, Point) {
	scanner := bufio.NewScanner(r)
	grid := make(map[Point]bool)
	rows, cols := 0, 0
	for j := 0; scanner.Scan(); j++ {
		line := scanner.Text()
		cols = len(line)
		for i, c := range line {
			if c == '#' {
				grid[Point{i, j}] = true
			}
		}
		rows += 1
	}
	// Return grid size too
	return grid, Point{cols, rows}
}

func part1(grid map[Point]bool, size Point) int {
	result := 0
	// For every # found, check for squares for distances 1, 2, 3...
	for point := range grid {
		maxDistance := utils.Min(size.X-point.X, size.Y-point.Y)
		for i := 1; i < maxDistance; i++ {
			otherCorners := [3]Point{
				Point{point.X, point.Y + i},
				Point{point.X + i, point.Y},
				Point{point.X + i, point.Y + i},
			}
			found := true
			for _, corner := range otherCorners {
				if _, ok := grid[corner]; !ok {
					found = false
					break
				}
			}
			if found {
				result += 1
			}
		}
	}
	return result
}

func part2(grid map[Point]bool, size Point) int {
	result := 0
	// For every # found, check for squares for distances 1, 2, 3...
	for point := range grid {
		maxDistance := size.X - point.X
		for i := 1; i < maxDistance; i++ {
			for j := 0; j < i; j++ {
				otherCorners := [3]Point{
					Point{point.X + j, point.Y + i - j},
					Point{point.X + i - j, point.Y - j},
					Point{point.X + i, point.Y + i - 2*j},
				}
				found := true
				for _, corner := range otherCorners {
					if _, ok := grid[corner]; !ok {
						found = false
						break
					}
				}
				if found {
					result += 1
				}
			}
		}
	}
	return result
}
