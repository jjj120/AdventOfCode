package main

import (
	"fmt"
	"strings"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 8
const selectExample = false

func getPassword(seed string, start int, length int) string {
	fmt.Printf("Seed: %s, start: %d, length: %d\n", seed, start, length)
	str := make([]rune, 0, start+length)
	for _, c := range seed {
		str = append(str, c)
	}

	i := 1
	for len(str) < start+length {
		toAppend := str[i-1 : i+i-1]
		toAppendReversed := make([]rune, len(toAppend))
		for j, c := range toAppend {
			toAppendReversed[len(toAppend)-1-j] = c
		}
		// fmt.Printf("Appending: %s\n", string(toAppendReversed))
		str = append(str, toAppendReversed...)
		// fmt.Printf("Got %s\n", string(str))
		i++
	}

	fmt.Printf("Generated string: %s\n", string(str))

	return string(str)[start-1 : start+length-1]
}

func handleLines(lines []string) string {
	var seed string
	var pwStart int
	var pwLength int

	_, err := fmt.Sscanf(lines[0], "Seed: %s", &seed)
	aoc.Check(err)
	_, err = fmt.Sscanf(lines[1], "Password start: %d", &pwStart)
	aoc.Check(err)
	_, err = fmt.Sscanf(lines[2], "Password length: %d", &pwLength)
	aoc.Check(err)

	pw := getPassword(seed, pwStart, pwLength)

	return pw
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sol := handleLines(lines)

	fmt.Printf("Solution: %s\n", sol)
	aoc.Assertf(!selectExample || (strings.Compare(sol, "dceacbed") == 0), "Solution does not match expected value. Got: %s, Expected: dceacbed", sol)
}
