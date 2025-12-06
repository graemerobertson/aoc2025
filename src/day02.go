package aoc

import (
	"fmt"
	"strconv"
	"strings"
)

func hasRepeatingHalves(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	mid := len(s) / 2
	return s[:mid] == s[mid:]
}

func hasRepeatingPattern(s string) bool {
	for i := 2; i <= len(s); i++ {
		if len(s)%i == 0 {
			patternLen := len(s) / i
			pattern := s[:patternLen]
			if strings.Repeat(pattern, i) == s {
				return true
			}
		}
	}
	return false
}

func Day02() {
	lines := parseInputFile(2)

	var (
		part1 int
		part2 int
	)

	productIDRanges := strings.Split(lines[0], ",")
	for _, productIDRange := range productIDRanges {
		var startID, endID int
		_, err := fmt.Sscanf(productIDRange, "%d-%d", &startID, &endID)
		if err != nil {
			fmt.Printf("Error parsing product ID range '%s': %v\n", productIDRange, err)
			return
		}

		for id := startID; id <= endID; id++ {
			stringID := strconv.Itoa(id)

			if hasRepeatingHalves(stringID) {
				part1 += id
			}

			if hasRepeatingPattern(stringID) {
				part2 += id
			}
		}
	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
