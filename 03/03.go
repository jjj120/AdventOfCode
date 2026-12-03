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
	maxX := len(lines[0])
	maxY := len(lines)

	for y2 := y; y2 < maxY; y2++ {
		for x2 := x + 1; x2 < maxX; x2++ {
			if x == x2 && y == y2 {
				continue
			}

			if lines[y2][x2] == CORNER {
				// second corner found
				xDiff := x2 - x
				yDiff := y2 - y

				x3 := x - yDiff
				y3 := y + xDiff

				x4 := x2 - yDiff
				y4 := y2 + xDiff

				if !((x3 < maxX) && (y3 < maxY) && (x3 >= 0) && (y3 >= 0)) {
					continue
				}
				if !((x4 < maxX) && (y4 < maxY) && (x4 >= 0) && (y4 >= 0)) {
					continue
				}
				if lines[y3][x3] == CORNER && lines[y4][x4] == CORNER {
					squares++
				}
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

	aoc.Assert(sum != 2271, "Prev. solution!")
}
