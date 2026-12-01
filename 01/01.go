package main

import (
	"fmt"
	"strconv"
    "sort"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 01
const selectExample = false

func handleLines(lines []string) int {
	m := make(map[int]int)
	for _, line := range lines {
	    num, err := strconv.Atoi(line)
		aoc.Check(err)
		m[num] += 1
	}
	// fmt.Println(m)


	keys := make([]int, 0, len(m))

    for key := range m {
        keys = append(keys, key)
    }

    sort.SliceStable(keys, func(i, j int) bool{
        return m[keys[i]] < m[keys[j]]
    })
    // fmt.Println(keys)

	return keys[0] * keys[1] * keys[2]
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)

	if selectExample {
		aoc.Assert(sum == 193050, "Example not correct.")
	}
}
