package aoc

import (
	"fmt"
	"math"
	"sort"
)

const (
	part1Iterations = 1000
)

type junctionBox struct {
	x int
	y int
	z int
}

func (jb junctionBox) distanceTo(other junctionBox) float64 {
	dx := jb.x - other.x
	dy := jb.y - other.y
	dz := jb.z - other.z
	return math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
}

type junctionBoxPair struct {
	jb1Index int
	jb2Index int
	distance float64
}

func createSortedJunctionBoxPairs(junctionBoxes []junctionBox) []junctionBoxPair {
	var junctionBoxPairs []junctionBoxPair

	for i, jb1 := range junctionBoxes[:len(junctionBoxes)-1] {
		for j, jb2 := range junctionBoxes[i+1:] {
			junctionBoxPairs = append(junctionBoxPairs, junctionBoxPair{
				jb1Index: i,
				jb2Index: i + 1 + j,
				distance: jb1.distanceTo(jb2),
			})
		}
	}

	sort.Slice(junctionBoxPairs, func(jb1, jb2 int) bool {
		return junctionBoxPairs[jb1].distance < junctionBoxPairs[jb2].distance
	})

	return junctionBoxPairs
}

func Day08() {
	lines := parseInputFile(8)

	var (
		part1            int
		part2            int
		junctionBoxes    []junctionBox = make([]junctionBox, len(lines))
		junctionBoxPairs []junctionBoxPair
	)

	for i, line := range lines {
		var x, y, z int
		_, err := fmt.Sscanf(line, "%d,%d,%d", &x, &y, &z)
		if err != nil {
			fmt.Printf("Error parsing line '%s': %v\n", line, err)
			return
		}

		junctionBoxes[i] = junctionBox{x, y, z}
	}

	junctionBoxPairs = createSortedJunctionBoxPairs(junctionBoxes)

	var junctionBoxIndexGroupIDMap map[int]int = make(map[int]int, len(junctionBoxes))
	for i := range junctionBoxes {
		junctionBoxIndexGroupIDMap[i] = -1
	}
	var groupIDJunctionBoxIndexMap map[int][]int = make(map[int][]int, len(junctionBoxes))

	var nextGroupIndex int = 0
	for i, jbp := range junctionBoxPairs {
		jb1GroupIndex := junctionBoxIndexGroupIDMap[jbp.jb1Index]
		jb2GroupIndex := junctionBoxIndexGroupIDMap[jbp.jb2Index]

		if jb1GroupIndex == -1 && jb2GroupIndex == -1 {
			junctionBoxIndexGroupIDMap[jbp.jb1Index] = nextGroupIndex
			junctionBoxIndexGroupIDMap[jbp.jb2Index] = nextGroupIndex
			groupIDJunctionBoxIndexMap[nextGroupIndex] = []int{jbp.jb1Index, jbp.jb2Index}
			nextGroupIndex++
		} else if jb1GroupIndex != -1 && jb2GroupIndex == -1 {
			junctionBoxIndexGroupIDMap[jbp.jb2Index] = jb1GroupIndex
			groupIDJunctionBoxIndexMap[jb1GroupIndex] = append(groupIDJunctionBoxIndexMap[jb1GroupIndex], jbp.jb2Index)
		} else if jb1GroupIndex == -1 && jb2GroupIndex != -1 {
			junctionBoxIndexGroupIDMap[jbp.jb1Index] = jb2GroupIndex
			groupIDJunctionBoxIndexMap[jb2GroupIndex] = append(groupIDJunctionBoxIndexMap[jb2GroupIndex], jbp.jb1Index)
		} else if jb1GroupIndex != jb2GroupIndex {
			for _, jbi := range groupIDJunctionBoxIndexMap[jb2GroupIndex] {
				junctionBoxIndexGroupIDMap[jbi] = jb1GroupIndex
				groupIDJunctionBoxIndexMap[jb1GroupIndex] = append(groupIDJunctionBoxIndexMap[jb1GroupIndex], jbi)
			}
			delete(groupIDJunctionBoxIndexMap, jb2GroupIndex)
		}

		if i == part1Iterations {

			var groupLengths []int
			for _, groupMembers := range groupIDJunctionBoxIndexMap {
				groupLengths = append(groupLengths, len(groupMembers))
			}

			sort.Slice(groupLengths, func(i, j int) bool {
				return groupLengths[i] > groupLengths[j]
			})

			part1 = groupLengths[0] * groupLengths[1] * groupLengths[2]

		}

		if len(groupIDJunctionBoxIndexMap) == 1 && junctionBoxIndexGroupIDMap[jbp.jb1Index] != -1 && len(groupIDJunctionBoxIndexMap[junctionBoxIndexGroupIDMap[jbp.jb1Index]]) == len(junctionBoxes) {
			part2 = junctionBoxes[jbp.jb1Index].x * junctionBoxes[jbp.jb2Index].x
			break
		}
	}

	fmt.Printf("Part 1 Answer: %d\n", part1)
	fmt.Printf("Part 2 Answer: %d\n", part2)
}
