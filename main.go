package main

import (
	aoc "aoc2025/src"
	"fmt"
	"os"
)

// Map day numbers (as strings) to their respective runner functions.
var runners = map[string]func(){
	"1": aoc.Day01,
	"2": aoc.Day02,
	"3": aoc.Day03,
	"4": aoc.Day04,
	"5": aoc.Day05,
	"6": aoc.Day06,
	"7": aoc.Day07,
	"8": aoc.Day08,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <day_number>")
		os.Exit(1)
	}

	// The day number (e.g., "1")
	day := os.Args[1]

	runFunc, ok := runners[day]
	if !ok {
		fmt.Printf("Error: No solution found for Day %s\n", day)
		os.Exit(1)
	}

	runFunc()
}
