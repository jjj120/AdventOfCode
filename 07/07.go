package main

import (
	"fmt"
	"slices"
	"strings"

	"gonum.org/v1/gonum/mat"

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
	name              string
	pos               aoc.Vec2d
	hasPos            bool
	posType           positionType
	relativeTo        string
	relativeOffset    aoc.Vec2d
	betweenNodes      [2]string
	placementAttempts int
}

const searchForName = "X"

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

/*
	func oneHasPos(positions []Position) bool {
		for _, pos := range positions {
			if pos.hasPos {
				return true
			}
		}
		return false
	}

	func getPlacedPosition(positions []Position) (Position, bool) {
		for _, pos := range positions {
			if pos.hasPos {
				return pos, true
			}
		}
		return Position{}, false
	}

	func placeRelativePosition(pos Position, mapPositions *map[string][]Position) bool {
		relativePos, ok := (*mapPositions)[pos.relativeTo]
		if !ok {
			// position relative to here does not exist. If the current node is already placed, we can place the new node too.
			if pos.hasPos {
				newPosition := Position{
					name:           pos.relativeTo,
					pos:            pos.pos.Sub(pos.relativeOffset),
					hasPos:         false,
					posType:        positionRelative,
					relativeTo:     pos.name,
					relativeOffset: pos.relativeOffset.MulScalar(-1),
				}
				(*mapPositions)[pos.relativeTo] = append((*mapPositions)[pos.relativeTo], newPosition)
				return true
			} else {
				// unsuccessful placement, retry later
				return false
			}
		}

		placedPos, ok := getPlacedPosition(relativePos)
		if !ok {
			// unsuccessful placement, retry later
			return false
		}

		pos.pos = placedPos.pos.Add(pos.relativeOffset)
		pos.hasPos = true
		(*mapPositions)[pos.name] = append((*mapPositions)[pos.name], pos)
		return true
	}

	func placeBetweenPosition(pos Position, mapPositions *map[string][]Position) bool {
		selfAlreadyPlaced := oneHasPos((*mapPositions)[pos.name])

		pos1, ok1 := (*mapPositions)[pos.betweenNodes[0]]
		pos2, ok2 := (*mapPositions)[pos.betweenNodes[1]]
		placedPos1, placed1 := getPlacedPosition(pos1)
		placedPos2, placed2 := getPlacedPosition(pos2)

		if !ok1 {
			if selfAlreadyPlaced && ok2 && placed2 {
				// current node is already placed and the second node exists and is placed
				// we can place the current node

				// (b-a)*2 + a 2b-2a+a = 2b-a
				newPosition := Position{
					name:           pos.betweenNodes[0],
					pos:            pos.pos.MulScalar(2).Sub(placedPos2.pos),
					hasPos:         true,
					posType:        positionRelative,
					relativeTo:     pos.betweenNodes[1],
					relativeOffset: pos.pos.MulScalar(-1).Add(placedPos2.pos),
				}
				(*mapPositions)[pos.betweenNodes[0]] = append((*mapPositions)[pos.betweenNodes[0]], newPosition)
				return true
			} else {
				// retry later
				return false
			}
		}
		if !ok2 {
			if selfAlreadyPlaced && ok1 && placed1 {
				// current node is already placed and the first node exists and is placed
				// we can place the current node

				// (a-b)*2 + b 2a-2b+b = 2a-b
				newPosition := Position{
					name:           pos.betweenNodes[1],
					pos:            pos.pos.MulScalar(2).Sub(placedPos1.pos),
					hasPos:         true,
					posType:        positionRelative,
					relativeTo:     pos.betweenNodes[0],
					relativeOffset: pos.pos.MulScalar(-1).Add(placedPos1.pos),
				}
				(*mapPositions)[pos.betweenNodes[1]] = append((*mapPositions)[pos.betweenNodes[1]], newPosition)
				return true
			} else {
				// retry later
				return false
			}
		}
		if !placed1 || !placed2 {
			// retry later
			return false
		}

		pos.pos = placedPos1.pos.Add(placedPos2.pos).DivScalar(2)
		pos.hasPos = true
		(*mapPositions)[pos.name] = append((*mapPositions)[pos.name], pos)
		return true
	}

	func placePositions(mapPositions *map[string][]Position) {
		queue := make([]Position, 0)
		for _, pos := range *mapPositions {
			for _, p := range pos {
				if !p.hasPos {
					queue = append(queue, p)
				}
			}
		}

		for len(queue) > 0 {
			pos := queue[0]
			queue = queue[1:]

			if oneHasPos((*mapPositions)[searchForName]) {
				fmt.Println("Position X has been placed, stopping placement of other positions.")
				break
			}

			// fmt.Printf("Processing position: %s\n", pos.name)

			// if pos.placementAttempts > 10 {
			// 	fmt.Printf("Position %s has been attempted to be placed more than 10 times. Removing from map and queue.\n", pos.name)
			// 	delete(*mapPositions, pos.name)
			// 	continue
			// }

			switch pos.posType {
			case positionAbsolute:
				fmt.Println("Got absolute node into queue, this should not happen.")
				continue
			case positionRelative:
				success := placeRelativePosition(pos, mapPositions)
				if !success {
					// retry later
					queue = append(queue, pos)
					pos.placementAttempts++
				}

			case positionBetween:
				success := placeBetweenPosition(pos, mapPositions)
				if !success {
					// retry later
					queue = append(queue, pos)
					pos.placementAttempts++
				}
			}
		}
	}
*/

func placePositionsWithLinearEquations(mapPositions *map[string][]Position) map[string]aoc.Vec2d {
	posNames := make([]string, 0)
	for name, poses := range *mapPositions {
		posNames = append(posNames, name)
		for _, pos := range poses {
			if pos.posType == positionRelative {
				// add the relativeTo node to the list of positions if it does not exist yet
				if _, ok := (*mapPositions)[pos.relativeTo]; !ok {
					posNames = append(posNames, pos.relativeTo)
				}
			}
			if pos.posType == positionBetween {
				// add the between nodes to the list of positions if they do not exist yet
				if _, ok := (*mapPositions)[pos.betweenNodes[0]]; !ok {
					posNames = append(posNames, pos.betweenNodes[0])
				}
				if _, ok := (*mapPositions)[pos.betweenNodes[1]]; !ok {
					posNames = append(posNames, pos.betweenNodes[1])
				}
			}
		}
	}

	slices.Sort(posNames)
	posIndices := make(map[string]int)
	for i, name := range posNames {
		posIndices[name] = i
	}

	numPositions := len(posNames)
	// place positionA.X at 2*A, positionA.Y at 2*A+1, ...
	A := make([][]int, 0)
	b := make([]int, 0)

	for _, posList := range *mapPositions {
		for _, pos := range posList {
			switch pos.posType {
			case positionAbsolute:
				// absolute position: 1*a=pos
				row := make([]int, numPositions*2)
				row[posIndices[pos.name]*2] = 1
				row[posIndices[pos.name]*2+1] = 0
				A = append(A, row)
				b = append(b, pos.pos.X)

				row = make([]int, numPositions*2)
				row[posIndices[pos.name]*2] = 0
				row[posIndices[pos.name]*2+1] = 1
				A = append(A, row)
				b = append(b, pos.pos.Y)

			case positionRelative:
				// relative position:
				// a - b = offset
				row := make([]int, numPositions*2)
				row[posIndices[pos.name]*2] = 1
				row[posIndices[pos.relativeTo]*2] = -1
				A = append(A, row)
				b = append(b, pos.relativeOffset.X)

				row = make([]int, numPositions*2)
				row[posIndices[pos.name]*2+1] = 1
				row[posIndices[pos.relativeTo]*2+1] = -1
				A = append(A, row)
				b = append(b, pos.relativeOffset.Y)

			case positionBetween:
				// between position:
				// a = (b+c)/2
				// 2a = b+c
				// => 2*a - b - c = 0
				row := make([]int, numPositions*2)
				row[posIndices[pos.name]*2] = 2
				row[posIndices[pos.betweenNodes[0]]*2] = -1
				row[posIndices[pos.betweenNodes[1]]*2] = -1
				A = append(A, row)
				b = append(b, 0)

				row = make([]int, numPositions*2)
				row[posIndices[pos.name]*2+1] = 2
				row[posIndices[pos.betweenNodes[0]]*2+1] = -1
				row[posIndices[pos.betweenNodes[1]]*2+1] = -1
				A = append(A, row)
				b = append(b, 0)
			}
		}
	}

	rows := len(A)
	cols := len(A[0])

	aFlat := make([]float64, rows*cols)
	bFloat := make([]float64, rows)

	for i := 0; i < rows; i++ {
		bFloat[i] = float64(b[i])
		for j := 0; j < cols; j++ {
			aFlat[i*cols+j] = float64(A[i][j])
		}
	}

	matA := mat.NewDense(rows, cols, aFlat)
	vecB := mat.NewVecDense(rows, bFloat)
	var x mat.VecDense

	if err := x.SolveVec(matA, vecB); err != nil {
		fmt.Println("Error solving linear equations:", err)
		return nil
	}

	solutionMap := make(map[string]aoc.Vec2d)

	for name, idx := range posIndices {
		fmt.Printf("Position %s: %f,%f\n", name, x.AtVec(idx*2), x.AtVec(idx*2+1))
		newPosition := aoc.Vec2d{X: int(x.AtVec(idx*2) + 0.5), Y: int(x.AtVec(idx*2+1) + 0.5)}
		solutionMap[name] = newPosition
	}
	return solutionMap
}

func handleLines(lines []string) aoc.Vec2d {
	mapPositions := make(map[string][]Position)
	for _, line := range lines {
		pos := parsePosition(line)
		if _, ok := mapPositions[pos.name]; !ok {
			mapPositions[pos.name] = []Position{}
		}
		mapPositions[pos.name] = append(mapPositions[pos.name], pos)
	}
	solutionMap := placePositionsWithLinearEquations(&mapPositions)

	sol, ok := solutionMap[searchForName]
	if !ok {
		fmt.Println("Position searched for does not exist in the solution map.")
		return aoc.Vec2d{X: 0, Y: 0}
	}

	return sol
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sol := handleLines(lines)

	fmt.Printf("Solution: %d,%d\n", sol.X, sol.Y)
}
