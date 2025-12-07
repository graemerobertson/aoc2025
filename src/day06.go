package aoc

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	addition       rune = '+'
	multiplication rune = '*'
	space          byte = ' '
)

type mathProblem struct {
	values  []int
	operand rune
}

func (mp mathProblem) calculate() int {
	switch mp.operand {
	case addition:
		sum := 0
		for _, v := range mp.values {
			sum += v
		}
		return sum
	case multiplication:
		product := 1
		for _, v := range mp.values {
			product *= v
		}
		return product
	default:
		fmt.Printf("Unknown operand '%c' in problem\n", mp.operand)
		return 0
	}
}

func solvePart1(lines []string) int {
	mathsProblems := make([]mathProblem, len(strings.Fields(lines[0])))

	for _, line := range lines {
		values := strings.Fields(line)
		for i, v := range values {
			num, err := strconv.Atoi(v)
			if err == nil {
				mathsProblems[i].values = append(mathsProblems[i].values, num)
			} else {
				mathsProblems[i].operand = rune(v[0])
			}
		}
	}

	total := 0
	for _, problem := range mathsProblems {
		total += problem.calculate()
	}
	return total
}

func extractColumnAsNumber(lines []string, columnIndex int) (int, error) {
	var column strings.Builder
	for _, line := range lines[:len(lines)-1] {
		column.WriteByte(line[columnIndex])
	}
	return strconv.Atoi(strings.TrimSpace(column.String()))
}

func solvePart2(lines []string) int {
	var (
		operand          rune
		currentOperation int
		total            int
	)

	lastLineIndex := len(lines) - 1
	for i := 0; i < len(lines[0]); i++ {
		// Check for operand in last line
		if lines[lastLineIndex][i] != space {
			operand = rune(lines[lastLineIndex][i])
			total += currentOperation
			switch operand {
			case addition:
				currentOperation = 0
			case multiplication:
				currentOperation = 1
			default:
				fmt.Printf("Unknown operand '%c' in last line\n", operand)
				return 0
			}
		}

		// Process column number
		num, err := extractColumnAsNumber(lines, i)
		if err == nil {
			switch operand {
			case addition:
				currentOperation += num
			case multiplication:
				currentOperation *= num
			default:
				fmt.Printf("Unknown operand '%c' in last line\n", operand)
				return 0
			}
		}
	}

	// Add the final operation
	return total + currentOperation
}

func Day06() {
	lines := parseInputFile(6)

	part1 := solvePart1(lines)
	part2 := solvePart2(lines)

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
