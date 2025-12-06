package aoc

import (
	"fmt"
)

const (
	part1Batteries = 2
	part2Batteries = 12
)

func calculateJoltage(bank string, numberOfBatteries int) int {
	var (
		startingIndex int
		joltage       int
	)

	for i := 0; i < numberOfBatteries; i++ {
		var candidateDigit int
		for j := startingIndex; j <= len(bank)-numberOfBatteries+i; j++ {
			digit := int(bank[j] - '0')
			if digit > candidateDigit {
				startingIndex = j + 1
				candidateDigit = digit
			}
		}
		multiplier := 1
		for k := 0; k < numberOfBatteries-i-1; k++ {
			multiplier *= 10
		}
		joltage += candidateDigit * multiplier
	}

	return joltage
}

func Day03() {
	lines := parseInputFile(3)

	var (
		part1 int
		part2 int
	)

	for _, bank := range lines {
		part1 += calculateJoltage(bank, part1Batteries)
		part2 += calculateJoltage(bank, part2Batteries)

	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
