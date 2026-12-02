package main

import (
	"fmt"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 02
const selectExample = false

var runeToPosLookup = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var posToRuneLookup = map[int]rune{
	0: 'r',
	1: 'o',
	2: 'y',
	3: 'g',
	4: 'b',
	5: 'v',
}

type Robot struct {
	position int
	distance int
}

func (r *Robot) travelToNext(nextPosRune rune) {
	nextPos := convertRuneToPos(nextPosRune)

	if r.position == nextPos {
		// go to next waypoint of same type
		r.distance += 6
		// fmt.Printf("Got the same  position (got %q, am at %q), increasing distance by %v\n", nextPosRune, posToRuneLookup[r.position], 6)
	} else {
		// different type of waypoint
		r.distance += (nextPos - r.position + 6) % 6
		// fmt.Printf("Got different position (got %q, am at %q), increasing distance by %v\n", nextPosRune, posToRuneLookup[r.position], (nextPos-r.position+6)%6)
		r.position = nextPos
	}
}

func convertRuneToPos(pos rune) int {
	return runeToPosLookup[pos]
}

func handleLines(lines []string) int {
	robot := Robot{position: 0, distance: 0}
	for _, line := range lines {
		for _, r := range line {
			robot.travelToNext(r)
		}

		if selectExample {
			// debug print, example has multiple lines
			fmt.Println(robot.distance)
			// fmt.Println()
			robot.distance = 0
			robot.position = 0
		}
	}
	return robot.distance
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)
}
