package main

import (
	"fmt"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 03
const selectExample = false

const CORNER = '#'

func count_squares(lines []string, x, y int) int {
	squares := 0
	for x2 := x + 1; x2 < len(lines[0]); x2++ {
		element := lines[y][x2]
		if element == CORNER {
			// found second corner
			diff := x2 - x
			y2 := y + diff
			if y2 >= len(lines) {
				// oob
				break
			}

			if (lines[y2][x] == CORNER) && (lines[y2][x2] == CORNER) {
				squares++
			}
		}
	}
	return squares
}

func handleLines(lines []string) int {
	squares := 0
	for y, line := range lines {
		for x, element := range line {
			if element == CORNER {
				squares += count_squares(lines, x, y)
			}
		}
	}
	return squares
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)
}
