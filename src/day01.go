package aoc

import (
	"fmt"
)

const (
	circleSize    = 100
	startingValue = 50
)

type Direction rune

const (
	Right Direction = 'R'
	Left  Direction = 'L'
)

func Day01() {
	lines := parseInputFile(1)

	var (
		part1        int
		part2        int
		currentValue = startingValue
	)

	for _, line := range lines {
		var turn Direction
		var distance int
		_, err := fmt.Sscanf(line, "%c%d", &turn, &distance)
		if err != nil {
			fmt.Printf("Error parsing line '%s': %v\n", line, err)
			return
		}

		part2 += distance / circleSize
		distance = distance % circleSize

		// Update current_value based on turn and distance
		switch turn {
		case Right:
			if currentValue+distance >= circleSize {
				part2++
			}
			currentValue = ((currentValue+distance)%circleSize + circleSize) % circleSize
		case Left:
			if currentValue != 0 && currentValue-distance <= 0 {
				part2++
			}
			currentValue = ((currentValue-distance)%circleSize + circleSize) % circleSize
		default:
			fmt.Printf("Invalid turn character '%c' in line '%s'\n", turn, line)
			return
		}

		if currentValue == 0 {
			part1++
		}
	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
