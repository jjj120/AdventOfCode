package main

import (
	"fmt"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 9
const selectExample = false

var neighbors = []aoc.Vec2d{
	{X: 0, Y: -1},
	{X: 0, Y: 1},
	{X: -1, Y: 0},
	{X: 1, Y: 0},
}

func checkFill(pcb [][]rune, x, y int) (rune, bool) {
	// check if all neighbors are the same and not empty
	topConnection := y > 0 && (pcb[y-1][x] == 'F' || pcb[y-1][x] == '7' || pcb[y-1][x] == '|')
	topBlocked := y == 0 || pcb[y-1][x] == '#' || pcb[y-1][x] == '-' || pcb[y-1][x] == 'L' || pcb[y-1][x] == 'J'
	bottomConnection := y < len(pcb)-1 && (pcb[y+1][x] == 'L' || pcb[y+1][x] == 'J' || pcb[y+1][x] == '|')
	bottomBlocked := y == len(pcb)-1 || pcb[y+1][x] == '#' || pcb[y+1][x] == '-' || pcb[y+1][x] == 'F' || pcb[y+1][x] == '7'
	leftConnection := x > 0 && (pcb[y][x-1] == 'F' || pcb[y][x-1] == 'L' || pcb[y][x-1] == '-')
	leftBlocked := x == 0 || pcb[y][x-1] == '#' || pcb[y][x-1] == '|' || pcb[y][x-1] == '7' || pcb[y][x-1] == 'J'
	rightConnection := x < len(pcb[0])-1 && (pcb[y][x+1] == '7' || pcb[y][x+1] == 'J' || pcb[y][x+1] == '-')
	rightBlocked := x == len(pcb[0])-1 || pcb[y][x+1] == '#' || pcb[y][x+1] == '|' || pcb[y][x+1] == 'F' || pcb[y][x+1] == 'L'

	// two blocked
	if topBlocked && bottomBlocked {
		return '-', true
	} else if leftBlocked && rightBlocked {
		return '|', true
	} else if topBlocked && leftBlocked {
		return 'F', true
	} else if topBlocked && rightBlocked {
		return '7', true
	} else if bottomBlocked && leftBlocked {
		return 'L', true
	} else if bottomBlocked && rightBlocked {
		return 'J', true
	}

	// two connections
	if topConnection && bottomConnection {
		return '|', true
	} else if leftConnection && rightConnection {
		return '-', true
	} else if topConnection && leftConnection {
		return 'J', true
	} else if topConnection && rightConnection {
		return 'L', true
	} else if bottomConnection && leftConnection {
		return '7', true
	} else if bottomConnection && rightConnection {
		return 'F', true
	}

	// one connection and two blocked with top or bottom connection
	if topConnection && bottomBlocked && leftBlocked {
		return 'L', true
	} else if topConnection && bottomBlocked && rightBlocked {
		return 'J', true
	} else if topConnection && leftBlocked && rightBlocked {
		return '|', true
	} else if bottomConnection && topBlocked && leftBlocked {
		return 'F', true
	} else if bottomConnection && topBlocked && rightBlocked {
		return '7', true
	} else if bottomConnection && leftBlocked && rightBlocked {
		return '|', true
	}

	// one connection and two blocked with left or right connection
	if leftConnection && rightBlocked && topBlocked {
		return '7', true
	} else if leftConnection && rightBlocked && bottomBlocked {
		return 'J', true
	} else if leftConnection && topBlocked && bottomBlocked {
		return '-', true
	} else if rightConnection && leftBlocked && topBlocked {
		return 'F', true
	} else if rightConnection && leftBlocked && bottomBlocked {
		return 'L', true
	} else if rightConnection && topBlocked && bottomBlocked {
		return '-', true
	}

	return ' ', false
}

func fillKnown(pcb [][]rune) [][]rune {
	// queue contains all coordinates where something changed, therefore all neighbors have to be checked if they are now clear to be filled
	queue := make([]aoc.Vec2d, 0, 100)

	for y, row := range pcb {
		for x, c := range row {
			if c == '.' {
				filledWith, filled := checkFill(pcb, x, y)
				if filled {
					pcb[y][x] = filledWith
					queue = append(queue, aoc.Vec2d{X: x, Y: y})
				}
			}
		}
	}

	for len(queue) > 0 {
		coord := queue[0]
		queue = queue[1:]

		for _, neighborOffset := range neighbors {
			neighbor := coord.Add(neighborOffset)

			if neighbor.Y < 0 || neighbor.Y >= len(pcb) || neighbor.X < 0 || neighbor.X >= len(pcb[0]) {
				continue
			}
			if pcb[neighbor.Y][neighbor.X] == '.' {
				filledWith, filled := checkFill(pcb, neighbor.X, neighbor.Y)
				if filled {
					pcb[neighbor.Y][neighbor.X] = filledWith
					queue = append(queue, neighbor)
				}
			}
		}
	}

	return pcb
}

func fillFull(pcb [][]rune) [][]rune {
	return pcb
}

func printTime(pcb [][]rune) int {
	printTimes := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	sum := 0
	for y, row := range pcb {
		for x, c := range row {
			if val, ok := printTimes[c]; ok {
				sum += val * (1 + x*1000 + y)
			}
		}
	}
	return sum
}

func printPCB(pcb [][]rune) {
	for _, row := range pcb {
		fmt.Println(string(row))
	}
}

func handleLines(lines []string) int {
	pcb := make([][]rune, 0, len(lines))
	for _, line := range lines {
		pcb = append(pcb, []rune(line))
	}

	pcbFilled := fillKnown(pcb)
	pcbFilled = fillFull(pcbFilled)
	printPCB(pcbFilled)

	return printTime(pcbFilled)
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)
}
