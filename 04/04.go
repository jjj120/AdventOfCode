package main

import (
	"fmt"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 04
const selectExample = false

const UNKNOWN = '?'

func checkBarcodeMatch(instructions string, barcode string) bool {
	// fmt.Printf("Checking if %s works to generate %s\n", instructions, barcode)
	chosenInstructions := []byte(instructions)
	for i, v := range chosenInstructions {
		// chose valid instructions if there are unknowns in there
		if v != UNKNOWN {
			continue
		}

		for i2 := i + len(chosenInstructions); i2 < len(barcode); i2 += len(chosenInstructions) {
			if barcode[i2] != UNKNOWN {
				// chose this color
				chosenInstructions[i] = barcode[i2]
			}
		}
		if chosenInstructions[i] == UNKNOWN {
			// every instruction here is dont care --> just chose anything, it wont make a difference
			chosenInstructions[i] = 'r'
		}
	}

	for baseIndex := 0; baseIndex < len(barcode); baseIndex += len(chosenInstructions) {
		for instIndex, inst := range chosenInstructions {
			if baseIndex+instIndex >= len(barcode) {
				// oob, everything up until here matched -- completed
				return true
			}

			barcodeIndex := baseIndex + instIndex
			barcodeInst := barcode[barcodeIndex]

			if barcodeInst == UNKNOWN {
				// barcode color unknown --> everything works
				continue
			}

			if barcodeInst != inst {
				// does not match --> broken
				return false
			}
		}
	}
	return true
}

func barcodeCost(barcode string) int {
	for instructionLength := 1; instructionLength <= len(barcode); instructionLength++ {
		instructions := barcode[:instructionLength]
		if checkBarcodeMatch(instructions, barcode) {
			return instructionLength
		}
	}
	panic("Found no barcode match (how?!)")
}

func handleLines(lines []string) int {
	completeCost := 0
	for _, line := range lines {
		completeCost += barcodeCost(line)
	}
	return completeCost
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)
}
