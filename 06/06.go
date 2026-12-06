package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 06
const selectExample = false

var fixedNodePositionsExample = map[int]aoc.Vec2d{
	1: {X: 11, Y: 20},
	2: {X: 10, Y: 22},
	3: {X: 12, Y: 20},
}

const findNodeExample = 7

var fixedNodePositionsReal = map[int]aoc.Vec2d{
	1: {X: 47, Y: 30},
	2: {X: 29, Y: 59},
	3: {X: 56, Y: 35},
}

const findNodeReal = 2026

func parseManualToMap(lines []string) map[int][]int {
	result := make(map[int][]int)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		source, err := strconv.Atoi(parts[0])
		aoc.Check(err)
		targets := strings.Split(parts[1], ",")
		for _, target := range targets {
			targetInt, err := strconv.Atoi(target)
			aoc.Check(err)
			result[source] = append(result[source], targetInt)
			result[targetInt] = append(result[targetInt], source)
		}
	}
	return result
}

func isCorner(nodeID int, graph map[int][]int) bool {
	return len(graph[nodeID]) == 2
}

func isEdge(nodeID int, graph map[int][]int) bool {
	return len(graph[nodeID]) == 3
}

func isMiddle(nodeID int, graph map[int][]int) bool {
	return len(graph[nodeID]) == 4
}

func graphToGrid(graph map[int][]int) map[int]aoc.Vec2d {
	corners := []int{}
	edges := []int{}
	middle := []int{}
	for nodeID, connectedNodes := range graph {
		if isCorner(nodeID, graph) {
			corners = append(corners, nodeID)
		} else if isEdge(nodeID, graph) {
			edges = append(edges, nodeID)
		} else if isMiddle(nodeID, graph) {
			middle = append(middle, nodeID)
		} else {
			panic(fmt.Sprintf("Node %d has %d connections, which is unexpected", nodeID, len(connectedNodes)))
		}
	}

	slices.Sort(corners)
	slices.Sort(graph[corners[0]])

	nodeToCoord := map[int]aoc.Vec2d{}

	queue := []int{graph[corners[0]][0], graph[corners[0]][1]}
	nodeToCoord[corners[0]] = aoc.Vec2d{X: 0, Y: 0}
	nodeToCoord[graph[corners[0]][0]] = aoc.Vec2d{X: 1, Y: 0}
	nodeToCoord[graph[corners[0]][1]] = aoc.Vec2d{X: 0, Y: 1}

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		currentCoord := nodeToCoord[currentNode]
		neighbors := graph[currentNode]
		slices.Sort(neighbors)

		for _, neighbor := range neighbors {
			if _, exists := nodeToCoord[neighbor]; !exists {
				fmt.Printf("Placing neighbor %d of current node %d at coord %v\n", neighbor, currentNode, currentCoord)

				// neighbor was not placed yet
				if currentCoord.X == 0 && isEdge(currentNode, graph) {
					// current node on left edge
					if isEdge(neighbor, graph) || isCorner(neighbor, graph) {
						// place neighbor on the same edge
						nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X, Y: currentCoord.Y + 1}
						queue = append(queue, neighbor)
						fmt.Println(1)
						continue
					}
				}
				if currentCoord.Y == 0 && isEdge(currentNode, graph) {
					// current node on bottom edge
					if isEdge(neighbor, graph) || isCorner(neighbor, graph) {
						// place neighbor on the same edge
						nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X + 1, Y: currentCoord.Y}
						queue = append(queue, neighbor)
						fmt.Println(2)
						continue
					}
				}
				if isCorner(currentNode, graph) {
					// current node is a corner, place the remaining neighbor on the other edge
					placedNeighbor := 0
					posPlacedNeighbor := aoc.Vec2d{}
					for _, n := range graph[currentNode] {
						if pos, exists := nodeToCoord[n]; exists {
							placedNeighbor = n
							posPlacedNeighbor = pos
							break
						}
					}
					// place the remaining neighbor on the other edge
					if posPlacedNeighbor.X == currentCoord.X {
						// other neighbor on the same X -> place this neighbor on the same Y
						nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X + 1, Y: currentCoord.Y}
						queue = append(queue, neighbor)
						fmt.Println(3)
						continue
					} else if posPlacedNeighbor.Y == currentCoord.Y {
						// other neighbor on the same Y -> place this neighbor on the same X
						nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X, Y: currentCoord.Y + 1}
						queue = append(queue, neighbor)
						fmt.Println(4)
						continue
					} else {
						panic(fmt.Sprintf("Corner node %d at %v has placed neighbor %d at unexpected position %v", currentNode, currentCoord, placedNeighbor, posPlacedNeighbor))
					}
				}

				if isEdge(currentNode, graph) {
					// current node is an edge, not on the bottom or left
					if isEdge(neighbor, graph) || isCorner(neighbor, graph) {
						// place neighbor on the same edge

						placedNeighbor := 0
						posPlacedNeighbor := aoc.Vec2d{}
						for _, n := range graph[currentNode] {
							if pos, exists := nodeToCoord[n]; exists {
								if isEdge(n, graph) || isCorner(n, graph) {
									placedNeighbor = n
									posPlacedNeighbor = pos
									break
								}
							}
						}
						_ = placedNeighbor
						if posPlacedNeighbor.X == currentCoord.X {
							// other neighbor on the same X
							nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X, Y: currentCoord.Y + 1}
							queue = append(queue, neighbor)
							fmt.Println(5)
							continue
						} else if posPlacedNeighbor.Y == currentCoord.Y {
							// other neighbor on the same Y
							nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X + 1, Y: currentCoord.Y}
							queue = append(queue, neighbor)
							fmt.Println(6)
							continue
						} else {
							queue = append(queue, currentNode)
							fmt.Println("Retry.2")
							continue
							// panic(fmt.Sprintf("Edge node %d at %v has placed neighbor %d at unexpected position %v", currentNode, currentCoord, placedNeighbor, posPlacedNeighbor))
						}
					}
				}

				// check if the neighbor can be placed below or to the right of the current node
				// is placable, if the neighbor has a connection to the node below-left or top-right of the current node
				topRight := aoc.Vec2d{X: currentCoord.X + 1, Y: currentCoord.Y - 1}
				bottomLeft := aoc.Vec2d{X: currentCoord.X - 1, Y: currentCoord.Y + 1}

				// check if any of the neighbors of the neighbor are at topLeft or bottomRight
				neighborNeighbors := graph[neighbor]
				placableBelow := false
				placableRight := false
				for _, nn := range neighborNeighbors {
					if coord, exists := nodeToCoord[nn]; exists {
						if coord == topRight {
							placableRight = true
							break
						}
						if coord == bottomLeft {
							placableBelow = true
							break
						}
					}
				}

				if placableBelow {
					nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X, Y: currentCoord.Y + 1}
					queue = append(queue, neighbor)
					fmt.Println(7)
					continue
				} else if placableRight {
					nodeToCoord[neighbor] = aoc.Vec2d{X: currentCoord.X + 1, Y: currentCoord.Y}
					queue = append(queue, neighbor)
					fmt.Println(8)
					continue
				} else {
					// try current node again later?
					queue = append(queue, currentNode)
					fmt.Println("Retry.")
					continue
				}
			}
		}
	}

	fmt.Println(nodeToCoord)

	return nodeToCoord
}

func analyzeGraph(graph map[int][]int) {
	// count connections in map
	connCount := map[int]int{}
	for key, value := range graph {
		connCount[len(value)]++
		fmt.Printf("Node %d has %d connections\n", key, len(value))
	}
	fmt.Println("Connection counts:")
	for conn, count := range connCount {
		fmt.Printf("%d connections: %d nodes\n", conn, count)
	}
}

func printGrid(grid [][]int) {
	for _, row := range grid {
		for _, cell := range row {
			fmt.Printf("%4d ", cell)
		}
		fmt.Println()
	}
}

func printGridMap(nodeToCoord map[int]aoc.Vec2d, highlightNode int) {
	maxX, maxY := 0, 0
	for _, coord := range nodeToCoord {
		if coord.X > maxX {
			maxX = coord.X
		}
		if coord.Y > maxY {
			maxY = coord.Y
		}
	}

	problems := []int{}

	fmt.Print("     ")
	for y := 0; y <= maxY; y++ {
		aoc.ColorPrintf("%4d ", aoc.ConstantToAnsiEscapeString(aoc.ANSI_GREEN_FG), y)
	}
	fmt.Println()

	for y := 0; y <= maxY; y++ {
		aoc.ColorPrintf("%4d ", aoc.ConstantToAnsiEscapeString(aoc.ANSI_GREEN_FG), y)
		for x := 0; x <= maxX; x++ {
			found := false
			for nodeID, coord := range nodeToCoord {
				if coord.X == x && coord.Y == y {
					if found {
						problems = append(problems, nodeID)
					} else {
						switch nodeID {
						case highlightNode:
							aoc.ColorPrintf("%4d", aoc.ConstantToAnsiEscapeString(aoc.ANSI_YELLOW_BG), nodeID)
							fmt.Print(" ")
						case 1, 2, 3:
							aoc.ColorPrintf("%4d", aoc.ConstantToAnsiEscapeString(aoc.ANSI_CYAN_BG), nodeID)
							fmt.Print(" ")
						default:
							fmt.Printf("%4d ", nodeID)
						}
					}
					found = true
				}
			}
			if !found {
				fmt.Print(" ██  ")
			}
		}
		fmt.Println()
	}
	if len(problems) > 0 {
		fmt.Println("Problems found:")
		for _, problem := range problems {
			fmt.Printf("Node %d\n", problem)
		}
	}
}

func findCenterNode(nodeToCoord map[int]aoc.Vec2d) int {
	maxX, maxY := 0, 0
	for _, coord := range nodeToCoord {
		if coord.X > maxX {
			maxX = coord.X
		}
		if coord.Y > maxY {
			maxY = coord.Y
		}
	}

	middleCoord := aoc.Vec2d{X: maxX / 2, Y: maxY / 2}

	for nodeID, coord := range nodeToCoord {
		if coord == middleCoord {
			return nodeID
		}
	}

	panic("No center node found")
}

func rotate(nodeToCoord *map[int]aoc.Vec2d, degrees int) {
	// only support 90, 180, 270 degrees
	if degrees%90 != 0 {
		panic("Only support 90, 180, 270 degrees")
	}

	for nodeID, coord := range *nodeToCoord {
		switch degrees {
		case 90:
			(*nodeToCoord)[nodeID] = coord.Rotate90()
		case 180:
			(*nodeToCoord)[nodeID] = coord.Rotate180()
		case 270:
			(*nodeToCoord)[nodeID] = coord.Rotate270()
		}
	}
}

func flipX(nodeToCoord *map[int]aoc.Vec2d) {
	for nodeID, coord := range *nodeToCoord {
		(*nodeToCoord)[nodeID] = aoc.Vec2d{X: -coord.X, Y: coord.Y}
	}
}

func flipY(nodeToCoord *map[int]aoc.Vec2d) {
	for nodeID, coord := range *nodeToCoord {
		(*nodeToCoord)[nodeID] = aoc.Vec2d{X: coord.X, Y: -coord.Y}
	}
}

func translate(nodeToCoord *map[int]aoc.Vec2d, translation aoc.Vec2d, inverse bool) {
	for nodeID, coord := range *nodeToCoord {
		if inverse {
			(*nodeToCoord)[nodeID] = coord.Sub(translation)
		} else {
			(*nodeToCoord)[nodeID] = coord.Add(translation)
		}
	}
}

func flipToMatchFixedPositions(nodeToCoord map[int]aoc.Vec2d, fixedNodePositions map[int]aoc.Vec2d) map[int]aoc.Vec2d {
	diff1_2_goal := fixedNodePositions[1].Sub(fixedNodePositions[2])
	diff1_3_goal := fixedNodePositions[1].Sub(fixedNodePositions[3])
	diff2_3_goal := fixedNodePositions[2].Sub(fixedNodePositions[3])

	diff1_2 := nodeToCoord[1].Sub(nodeToCoord[2])
	diff1_3 := nodeToCoord[1].Sub(nodeToCoord[3])
	diff2_3 := nodeToCoord[2].Sub(nodeToCoord[3])

	fmt.Printf("Diffs (goal):    1->2: %3v, 1->3: %3v, 2->3: %3v\n", diff1_2_goal, diff1_3_goal, diff2_3_goal)
	fmt.Printf("Diffs (current): 1->2: %3v, 1->3: %3v, 2->3: %3v\n", diff1_2, diff1_3, diff2_3)

	var nodeToCoordNew map[int]aoc.Vec2d

	// rotate to match the absolute values of the differences
	// try all 4 rotations
	for i := range 4 {
		if diff1_2.Abs() == diff1_2_goal.Abs() && diff1_3.Abs() == diff1_3_goal.Abs() && diff2_3.Abs() == diff2_3_goal.Abs() {
			fmt.Printf("Found matching rotation after %d rotations\n", i)

			nodeToCoordNew = make(map[int]aoc.Vec2d)
			maps.Copy(nodeToCoordNew, nodeToCoord)

			// flip to match the signs of the differences
			if diff1_2.X != diff1_2_goal.X {
				flipX(&nodeToCoordNew)
				diff1_2 = nodeToCoordNew[1].Sub(nodeToCoordNew[2])
				diff1_3 = nodeToCoordNew[1].Sub(nodeToCoordNew[3])
				diff2_3 = nodeToCoordNew[2].Sub(nodeToCoordNew[3])
			}

			if diff1_2.Y != diff1_2_goal.Y {
				flipY(&nodeToCoordNew)
				diff1_2 = nodeToCoordNew[1].Sub(nodeToCoordNew[2])
				diff1_3 = nodeToCoordNew[1].Sub(nodeToCoordNew[3])
				diff2_3 = nodeToCoordNew[2].Sub(nodeToCoordNew[3])
			}

			// translate to match the position of node 1
			translation := fixedNodePositions[1].Sub(nodeToCoordNew[1])
			translate(&nodeToCoordNew, translation, false)

			matches := true
			for nodeID, coord := range fixedNodePositions {
				readCoord := nodeToCoordNew[nodeID]
				if readCoord != coord {
					fmt.Printf("After flipping and translating, the position of node %d does not match the fixed position. Expected: %v, got: %v\n", nodeID, coord, readCoord)
					matches = false
				}
			}
			if matches {
				break
			}
		}
		rotate(&nodeToCoord, 90)
		diff1_2 = nodeToCoord[1].Sub(nodeToCoord[2])
		diff1_3 = nodeToCoord[1].Sub(nodeToCoord[3])
		diff2_3 = nodeToCoord[2].Sub(nodeToCoord[3])
	}

	fmt.Printf("Positions after:\n")
	for nodeID, coord := range fixedNodePositions {
		realCoord := nodeToCoordNew[nodeID]
		if realCoord != coord {
			fmt.Printf("  Node %d: %v (expected: %v)\n", nodeID, realCoord, coord)
		} else {
			fmt.Printf("  Node %d: %v (matches expected)\n", nodeID, realCoord)
		}
	}

	// this should also match the positions of node 2 and 3
	if nodeToCoordNew[2] != fixedNodePositions[2] || nodeToCoordNew[3] != fixedNodePositions[3] {
		panic("After flipping and translating, the positions of nodes 2 and 3 do not match the fixed positions.")
	}

	return nodeToCoordNew
}

func handleLines(lines []string) aoc.Vec2d {
	graph := parseManualToMap(lines)
	// analyzeGraph(graph)
	nodeToCoord := graphToGrid(graph)

	if selectExample {
		printGridMap(nodeToCoord, findNodeExample)
		flippedNodeToCoord := flipToMatchFixedPositions(nodeToCoord, fixedNodePositionsExample)
		return flippedNodeToCoord[findNodeExample]
	} else {
		printGridMap(nodeToCoord, findNodeReal)
		flippedNodeToCoord := flipToMatchFixedPositions(nodeToCoord, fixedNodePositionsReal)
		return flippedNodeToCoord[findNodeReal]
	}
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sol := handleLines(lines)

	fmt.Printf("Solution: %d,%d\n", sol.X, sol.Y)
}
