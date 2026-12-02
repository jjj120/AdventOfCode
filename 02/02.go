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
	position     int
	distance     int
	instructions map[int]int
}

func (r *Robot) parseInstructions(instructions string) {
	for _, ru := range instructions {
		r.instructions[convertRuneToPos(ru)] += 1
	}
}

func (r Robot) instructionsLeft() int {
	counter := 0
	for _, v := range r.instructions {
		counter += v
	}
	return counter
}

func (r *Robot) maximizeDistance() []int {
	waypoints := make([]int, 10)

	for r.instructionsLeft() > 0 {
		if r.instructions[r.position] > 0 {
			// there is a 6-length waypoint available
			waypoints = append(waypoints, r.position)
			r.instructions[r.position] -= 1
			r.travelToNextInt(r.position)
			continue
		}

		// find next best available instruction
		for offsetBack := 1; offsetBack < 6; offsetBack++ {
			nextPos := (r.position - offsetBack + 6) % 6
			if r.instructions[nextPos] > 0 {
				// take this instruction
				waypoints = append(waypoints, nextPos)
				r.instructions[nextPos] -= 1
				r.travelToNextInt(nextPos)
				break
			}
		}
	}

	return waypoints
}

func (r *Robot) travelToNextInt(nextPos int) {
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

func (r *Robot) travelToNextRune(nextPosRune rune) {
	nextPos := convertRuneToPos(nextPosRune)
	r.travelToNextInt(nextPos)
}

func convertRuneToPos(pos rune) int {
	return runeToPosLookup[pos]
}

func handleLines(lines []string) int {
	robot := Robot{position: 0, distance: 0, instructions: make(map[int]int)}
	for _, line := range lines {
		robot.parseInstructions(line)
		res := robot.maximizeDistance()
		fmt.Println(res)

		if selectExample {
			// debug print, example has multiple lines
			fmt.Println(robot.distance)
			fmt.Println()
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
