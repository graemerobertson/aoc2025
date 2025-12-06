package aoc

import (
	"bufio"
	"fmt"
	"os"
)

func parseInputFile(day int) []string {
	file, err := os.Open(fmt.Sprintf("data/day%02d.txt", day))
	if err != nil {
		panic(fmt.Sprintf("Error reading input: %v\n", err))
	}
	defer file.Close()

	// Read file into slice of lines
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
