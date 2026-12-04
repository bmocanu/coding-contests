package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main1() {
	defer utilities.TimeTrack(time.Now(), "main")
	var inputLines = make([]int, 2010)
	var inputSize = utilities.ReadFileToIntArray("aoc_2026/day01_input.txt", inputLines[0:]) //os.Args[1])
	var idMap = make(map[int]int)
	for index := range inputSize {
		var currentNr = inputLines[index]
		idMap[currentNr] = idMap[currentNr] + 1
	}
	var part1Result = make([]int, 3)
	var part2Result = make([]int, 3)
	for resultIndex := range 3 {
		var localMax = 0
		var localMaxId = 0
		var localMin = math.MaxInt32
		var localMinId = 0
		for key, value := range idMap {
			if value > localMax && !slices.Contains(part1Result, key) {
				localMax = value
				localMaxId = key
			}
			if value < localMin && !slices.Contains(part2Result, key) {
				localMin = value
				localMinId = key
			}
		}
		part1Result[resultIndex] = localMaxId
		part2Result[resultIndex] = localMinId
	}

	fmt.Println("Part 1:", part1Result[0]*part1Result[1]*part1Result[2])
	fmt.Println("Part 2:", part2Result[0]*part2Result[1]*part2Result[2])
}
