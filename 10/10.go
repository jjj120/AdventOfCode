package main

import (
	"fmt"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 10
const selectExample = false

const (
	PATH    = '.'
	ROBOT   = '@'
	SHELTER = 'S'
	CRYSTAL = '#'
)

var neighborOffsets = [4]aoc.Vec2d{
	{X: 1, Y: 0},
	{X: -1, Y: 0},
	{X: 0, Y: 1},
	{X: 0, Y: -1},
}

func includes(vecs []aoc.Vec2d, vec aoc.Vec2d) bool {
	for _, v := range vecs {
		if v == vec {
			return true
		}
	}
	return false
}

func flipGrid(grid [][]bool) [][]bool {
	flipped := make([][]bool, len(grid[0]))
	for new_y := range flipped {
		flipped[new_y] = make([]bool, len(grid))
		for new_x := range flipped[new_y] {
			flipped[new_y][new_x] = grid[new_x][new_y]
		}
	}
	return flipped
}

func processRegion(region [][]rune) int {
	robotStarts := []aoc.Vec2d{}
	shelters := []aoc.Vec2d{}
	boolMap := make([][]bool, len(region))
	for y, row := range region {
		boolMap[y] = make([]bool, len(row))
		for x, cell := range row {
			boolMap[y][x] = cell == CRYSTAL
			if cell == ROBOT {
				robotStarts = append(robotStarts, aoc.Vec2d{X: x, Y: y})
				region[y][x] = PATH
			}
			if cell == SHELTER {
				shelters = append(shelters, aoc.Vec2d{X: x, Y: y})
			}
		}
	}

	flippedMap := flipGrid(boolMap)
	for y, line := range region {
		for x, cell := range line {
			if flippedMap[x][y] {
				fmt.Print(aoc.UNICODE_BLOCK)
			} else if cell == SHELTER {
				fmt.Print("S")
			} else if includes(robotStarts, aoc.Vec2d{X: x, Y: y}) {
				fmt.Print("@")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}

	shortestPaths := make([][]int, len(robotStarts))
	for i := range shortestPaths {
		shortestPaths[i] = make([]int, len(shelters))
		for j := range shortestPaths[i] {
			shortestPaths[i][j] = -1
		}
	}

	for shelterIndex, shelter := range shelters {
		for robotIndex, robotStart := range robotStarts {
			path := aoc.FindShortestPath(flippedMap, robotStart, shelter)
			if len(path) == 0 {
				continue
			}
			shortestPaths[robotIndex][shelterIndex] = len(path) - 1
		}
	}

	// find the shortest combination of paths that gets all robots to shelters
	sum := 0
	for i := range shortestPaths {
		for j := range shortestPaths[i] {
			fmt.Printf("%d ", shortestPaths[i][j])
			if shortestPaths[i][j] != -1 {
				sum += shortestPaths[i][j]
			}
		}
		fmt.Println()
	}
	return sum
}

func handleLines(lines []string) int {
	currentRegion := [][]rune{}
	sol := 1
	for _, line := range lines {
		if len(line) == 0 {
			// break line
			sol *= processRegion(currentRegion)
			currentRegion = [][]rune{}
			continue
		}
		currentRegion = append(currentRegion, []rune(line))
	}
	sol *= processRegion(currentRegion)
	return sol
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)
}
