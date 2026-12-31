package utils

import (
	"bufio"
	"os"
	"sort"
	"strconv"
)

// Check panics if the error is not nil
func Check(e error) {
	if e != nil {
		panic(e)
	}
}

// Returns a Scanner and File pointer to the input file
func ParseInput(filename string) (*bufio.Scanner, *os.File) {
	file, err := os.Open(filename)
	Check(err)
	scanner := bufio.NewScanner(file)
	return scanner, file
}

func SortKeysByValue(m map[string]int, desc bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if desc {
			return m[keys[i]] > m[keys[j]]
		}
		return m[keys[i]] < m[keys[j]]
	})
	return keys
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Min(x, y int) int {
	if x < y {
		return x
	}
	return y
}

func Max(x, y int) int {
	if x > y {
		return x
	}
	return y
}

func Atoi(s string) int {
	n, err := strconv.Atoi(s)
	Check(err)
	return n
}
