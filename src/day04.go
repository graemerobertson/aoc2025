package aoc

import (
	"fmt"
)

const (
	rollOfPaper      rune = '@'
	empty            rune = '.'
	minAdjacentRolls int  = 4
)

var adjacentDirections = [8][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func removeRollsOfPaper(diagramLines []string) ([]string, int) {
	removedRollsCount := 0
	updatedDiagramLines := make([]string, len(diagramLines))
	copy(updatedDiagramLines, diagramLines)
	height := len(diagramLines)
	width := len(diagramLines[0])

	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			if rune(diagramLines[i][j]) == rollOfPaper {
				var adjacentRollsCount int
				for _, dir := range adjacentDirections {
					ni, nj := i+dir[0], j+dir[1]
					if ni >= 0 && ni < height && nj >= 0 && nj < width {
						if rune(diagramLines[ni][nj]) == rollOfPaper {
							adjacentRollsCount++
						}
					}
				}
				if adjacentRollsCount < minAdjacentRolls {
					updatedDiagramLines[i] = updatedDiagramLines[i][:j] + string(empty) + updatedDiagramLines[i][j+1:]
					removedRollsCount++
				}
			}
		}
	}
	return updatedDiagramLines, removedRollsCount
}

func Day04() {
	diagramLines := parseInputFile(4)

	var (
		part1 int
		part2 int
	)

	for {
		var removedThisRound int
		diagramLines, removedThisRound = removeRollsOfPaper(diagramLines)
		if part1 == 0 {
			part1 = removedThisRound
		}
		part2 += removedThisRound
		if removedThisRound == 0 {
			break
		}
	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
