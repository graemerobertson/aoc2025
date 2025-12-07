package aoc

import (
	"fmt"
	"sort"
)

type freshIngredientRange struct {
	startID int
	endID   int
}

func (fr freshIngredientRange) contains(id int) bool {
	return id >= fr.startID && id <= fr.endID
}

func (fr freshIngredientRange) size() int {
	return fr.endID - fr.startID + 1
}

func countAvailableFreshIngredients(sortedRanges []freshIngredientRange, availableIngredients []string) int {
	var count int

	for _, line := range availableIngredients {
		var ingredientID int
		_, err := fmt.Sscanf(line, "%d", &ingredientID)
		if err != nil {
			fmt.Printf("Error parsing line '%s': %v\n", line, err)
			panic(err)
		}
		isFresh := false
		for _, fr := range sortedRanges {
			if fr.contains(ingredientID) {
				isFresh = true
				break
			} else if ingredientID < fr.startID {
				break
			}
		}
		if isFresh {
			count++
		}
	}
	return count
}

func countTotalFreshIngredients(sortedRanges []freshIngredientRange) int {
	var (
		currentEnd int
		count      int
	)

	for _, fr := range sortedRanges {
		if fr.startID > currentEnd {
			count += fr.size()
			currentEnd = fr.endID
		} else if fr.endID > currentEnd {
			count += fr.endID - currentEnd
			currentEnd = fr.endID
		}
	}

	return count
}

func Day05() {
	lines := parseInputFile(5)

	var (
		part1                   int
		part2                   int
		freshRanges             []freshIngredientRange
		startOfIngredientsIndex int
	)

	for i, line := range lines {
		if len(line) == 0 {
			startOfIngredientsIndex = i + 1
			break
		}
		var startID, endID int
		_, err := fmt.Sscanf(line, "%d-%d", &startID, &endID)
		if err != nil {
			fmt.Printf("Error parsing line '%s': %v\n", line, err)
			return
		}

		freshRanges = append(freshRanges, freshIngredientRange{startID, endID})
	}

	// Sort the freshRanges by startID
	sort.Slice(freshRanges, func(i, j int) bool {
		return freshRanges[i].startID < freshRanges[j].startID
	})

	part1 = countAvailableFreshIngredients(freshRanges, lines[startOfIngredientsIndex:])
	part2 = countTotalFreshIngredients(freshRanges)

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
