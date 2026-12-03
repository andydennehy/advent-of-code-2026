Advent of Code solutions for 2026, in Go.

## What's different from last year

- **Tests per day:** each day has a `main_test.go` that checks `part1` and `part2` against the puzzle's example input before I run the real one.
- **Separate parsing:** `parse` is its own function, apart from `main`, so that `part1` and `part2` contain only puzzle logic.