package main

import (
	"fmt"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/stat/combin"

	aoc "github.com/jjj120/AdventOfCode/lib"
)

const day = 05
const selectExample = false

type buttonType int

const (
	Digit buttonType = iota
	Multiply
	Divide
	Replace
	Oct
	Backspace
)

type Button struct {
	typee    buttonType
	op1, op2 int
}

type Microwave struct {
	display int
	buttons []Button
}

func (m *Microwave) reset() {
	m.display = 0
}

func (m *Microwave) pressButton(buttonIndex int) int {
	// return the number displayed afterwards
	button := m.buttons[buttonIndex]

	switch button.typee {
	case Digit:
		m.display = m.display*10 + button.op1
	case Multiply:
		m.display *= button.op1
	case Divide:
		m.display /= button.op1
	case Replace:
		num, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(m.display), strconv.Itoa(button.op1), strconv.Itoa(button.op2)))
		aoc.Check(err)
		m.display = num
	case Oct:
		num, err := strconv.Atoi(strconv.FormatInt(int64(m.display), 8))
		aoc.Check(err)
		m.display = num
	case Backspace:
		m.display /= 10
	}

	return m.display
}

func (m *Microwave) pressButtons(buttonIndices []int) int {
	for _, buttonIndex := range buttonIndices {
		m.pressButton(buttonIndex)
	}
	return m.display
}

func parseButton(str string) Button {
	if strings.Contains(str, "oct") {
		return Button{typee: Oct} // no ops for oct
	}
	if strings.Contains(str, "bksp") {
		return Button{typee: Backspace} // no ops for backspace
	}
	if strings.Contains(str, "->") {
		return Button{typee: Replace, op1: int(str[1] - '0'), op2: int(str[4] - '0')}
	}
	if strings.Contains(str, "*") {
		return Button{typee: Multiply, op1: int(str[2] - '0')}
	}
	if strings.Contains(str, "/") {
		return Button{typee: Divide, op1: int(str[2] - '0')}
	}
	return Button{typee: Digit, op1: int(str[1] - '0')}
}

func parseButtons(line string) Microwave {
	buttonStrings := strings.Split(line, " ")
	buttons := make([]Button, len(buttonStrings))

	for i, buttonString := range buttonStrings {
		buttons[i] = parseButton(buttonString)
	}

	return Microwave{display: 0, buttons: buttons}
}

func handleLines(lines []string) int {
	numbersFound := make(map[int]bool)
	numbersFound[0] = true // starts at 0 --> no button press produces 0

	for _, line := range lines {
		microwave := parseButtons(line)
		fmt.Printf("Found those buttons: %v\n", microwave.buttons)
		for length := 1; length <= 3; length++ {
			fmt.Printf("Trying length %d/%d\n", length, len(microwave.buttons))
			lens := make([]int, length)
			for i := range lens {
				lens[i] = len(microwave.buttons)
			}
			gen := combin.NewCartesianGenerator(lens)
			buf := make([]int, length)
			for gen.Next() {
				buttons := gen.Product(buf)
				microwave.reset()
				result := microwave.pressButtons(buttons)
				numbersFound[result] = true
			}
		}
	}
	sum := 0
	for numFound, found := range numbersFound {
		if found {
			sum += numFound
			// fmt.Printf("Found: %d\n", numFound)
		}
	}
	return sum
}

func main() {
	lines, err := aoc.ParseInput(day, selectExample)
	aoc.Check(err)

	sum := handleLines(lines)

	fmt.Printf("Sum: %d\n", sum)

	aoc.Assert(!selectExample || sum == 4268, "Example wrong!")
}
