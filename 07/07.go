package main

import (
	"fmt"
	"strings"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 07
const selectExample = false

type positionType int

const (
	positionAbsolute positionType = iota
	positionRelative
	positionBetween
)

type Position struct {
	name           string
	pos            aoc.Vec2d
	hasPos         bool
	posType        positionType
	relativeTo     string
	relativeOffset aoc.Vec2d
	betweenNodes   [2]string
}

func parsePosition(line string) Position {
	var pos Position
	if strings.Contains(line, "at") {
		// A is at 10606,13707
		_, err := fmt.Sscanf(line, "%s is at %d,%d", &pos.name, &pos.pos.X, &pos.pos.Y)
		aoc.Check(err)
		pos.hasPos = true
		pos.posType = positionAbsolute
	}

	if strings.Contains(line, "from") {
		// B is +17,-161 from A
		_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &pos.name, &pos.relativeOffset.X, &pos.relativeOffset.Y, &pos.relativeTo)
		aoc.Check(err)
		pos.hasPos = false
		pos.posType = positionRelative
	}

	if strings.Contains(line, "between") {
		// D is between E and B
		_, err := fmt.Sscanf(line, "%s is between %s and %s", &pos.name, &pos.betweenNodes[0], &pos.betweenNodes[1])
		aoc.Check(err)
		pos.hasPos = false
		pos.posType = positionBetween
	}

	return pos
}

func placePositions(mapPositions *map[string]Position) {
	queue := make([]Position, 0)
	for _, pos := range *mapPositions {
		if !pos.hasPos {
			queue = append(queue, pos)
		}
	}

	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]

		// fmt.Printf("Processing position: %s\n", pos.name)

		switch pos.posType {
		case positionAbsolute:
			fmt.Println("Got absolute node into queue, this should not happen.")
			continue
		case positionRelative:
			relativePos, ok := (*mapPositions)[pos.relativeTo]
			if !ok {
				// position does not exist, we cannot place this node either.
				// remove this node from the map and from the queue, as it will never be placed.
				fmt.Printf("Position %s is relative to %s, which does not exist. Removing from map and queue.\n", pos.name, pos.relativeTo)
				delete(*mapPositions, pos.name)
				continue
			}
			if !relativePos.hasPos {
				// retry later
				queue = append(queue, pos)
				continue
			}
			pos.pos = relativePos.pos.Add(pos.relativeOffset)
			pos.hasPos = true
			(*mapPositions)[pos.name] = pos
		case positionBetween:
			pos1, ok1 := (*mapPositions)[pos.betweenNodes[0]]
			pos2, ok2 := (*mapPositions)[pos.betweenNodes[1]]
			if !ok1 {
				fmt.Printf("Position %s is between %s and %s, but %s does not exist. Removing from map and queue.\n", pos.name, pos.betweenNodes[0], pos.betweenNodes[1], pos.betweenNodes[0])
				delete(*mapPositions, pos.name)
				continue
			}
			if !ok2 {
				fmt.Printf("Position %s is between %s and %s, but %s does not exist. Removing from map and queue.\n", pos.name, pos.betweenNodes[0], pos.betweenNodes[1], pos.betweenNodes[1])
				delete(*mapPositions, pos.name)
				continue
			}
			if !pos1.hasPos || !pos2.hasPos {
				// retry later
				queue = append(queue, pos)
				continue
			}
			pos.pos = pos1.pos.Add(pos2.pos).DivScalar(2)
			pos.hasPos = true
			(*mapPositions)[pos.name] = pos
		}
	}
}

func handleLines(lines []string) aoc.Vec2d {
	mapPositions := make(map[string]Position)
	for _, line := range lines {
		pos := parsePosition(line)
		mapPositions[pos.name] = pos
	}
	placePositions(&mapPositions)
	return mapPositions["SHOVEL"].pos
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sol := handleLines(lines)

	fmt.Printf("Solution: %d,%d\n", sol.X, sol.Y)
}
