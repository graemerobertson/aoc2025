package aoc

import (
	"fmt"
	"strings"
)

const (
	startPosition rune = 'S'
	emptySpace    rune = '.'
	splitter      rune = '^'
)

func Day07() {
	lines := parseInputFile(7)

	var (
		part1 int
		part2 int
		beams map[int]int = make(map[int]int)
	)

	startPosition := strings.Index(lines[0], string(startPosition))
	beams[startPosition] = 1

	for _, line := range lines[1:] {
		nextBeams := make(map[int]int)
		for beam, numberOfTimelines := range beams {
			switch rune(line[beam]) {
			case emptySpace:
				nextBeams[beam] += numberOfTimelines
			case splitter:
				part1++
				nextBeams[beam+1] += numberOfTimelines
				nextBeams[beam-1] += numberOfTimelines
			default:
				panic(fmt.Sprintf("Unexpected character '%c' at line '%s'", line[beam], line))

			}
		}
		beams = nextBeams
	}

	for _, count := range beams {
		part2 += count
	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
