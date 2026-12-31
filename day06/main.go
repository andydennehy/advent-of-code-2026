package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/andydennehy/advent-of-code-2026/utils"
)

type Point struct{ x, y int }

func main() {
	file, err := os.Open("input.txt")
	utils.Check(err)
	defer file.Close()
	input := parse(file)
	fmt.Println(part1(input))
	anchors := map[string]Point{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	fmt.Println(part2(input, anchors, "2026"))
}

func parse(r io.Reader) map[string][]string {
	scanner := bufio.NewScanner(r)
	// Store as adjacency list
	adjList := make(map[string][]string)
	for scanner.Scan() {
		utils.Check(scanner.Err())
		parts := strings.Split(scanner.Text(), "-")
		source := parts[0]
		destinationList := strings.SplitSeq(parts[1], ",")
		for destination := range destinationList {
			adjList[source] = append(adjList[source], destination)
			adjList[destination] = append(adjList[destination], source)
		}
	}
	return adjList
}

// bfs returns the distance from start to every reachable node
func bfs(input map[string][]string, start string) map[string]int {
	queue := []string{start}
	dist := map[string]int{start: 0}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbor := range input[current] {
			if _, seen := dist[neighbor]; !seen {
				dist[neighbor] = dist[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return dist
}

func part1(input map[string][]string) string {
	// Measure maximum distance reached by BFS from each node
	// Return node with the maximum distance
	bestNode, bestDistance := "", math.MaxInt
	for node := range input {
		distance := slices.Max(slices.Collect(maps.Values(bfs(input, node))))
		if distance < bestDistance {
			bestNode, bestDistance = node, distance
		}
	}
	return bestNode
}

func part2(input map[string][]string, anchors map[string]Point, target string) string {
	placed := maps.Clone(anchors)

	// Keep placing lights until the target has a position
	for {
		for id := range input {
			options := possiblePoints(bfs(input, id), placed)
			if len(options) == 1 {
				placed[id] = options[0]
			}
		}
		if p, ok := placed[target]; ok {
			return fmt.Sprintf("%d,%d", p.x, p.y)
		}
	}
}

func possiblePoints(distances map[string]int, placed map[string]Point) []Point {
	var points []Point
	for x := 0; x <= 100; x++ {
		for y := 0; y <= 100; y++ {
			fits := true
			for id, p := range placed {
				if utils.Abs(x-p.x)+utils.Abs(y-p.y) != distances[id] {
					fits = false
					break
				}
			}
			if fits {
				points = append(points, Point{x, y})
			}
		}
	}
	return points
}
