package main

import (
	"fmt"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

type TravelOption struct {
	travelLength      int
	newColorPathIndex int
}

func main() {
	defer utilities.TimeTrack(time.Now(), "day2")
	var input = utilities.ReadFileToString("aoc_2026/day2_input.txt")
	var colorPath = "roygbv"
	var part1TravelLength = 0
	var colorPathIndex = 0 // start at red

	for _, nextDest := range input {
		var travelLength = 0
		colorPathIndex, travelLength = travel(nextDest, colorPath, colorPathIndex)
		part1TravelLength += travelLength
	}
	fmt.Println("Part 1: ", part1TravelLength)

	var inputMap = convertInputToLetterMap(input)
	var commandsExecuted = len(input)
	var part2TravelLength = 0
	colorPathIndex = 0
	for commandsExecuted > 0 {
		var travelMap = calculateTravelLengthForEachColor(inputMap, colorPath, colorPathIndex)
		var maxTravelLength = 0
		var maxTravelLengthRune = rune(0)
		var maxTravelLengthNewColorPathIndex = 0
		for mapRune, mapTravelOption := range travelMap {
			if mapTravelOption.travelLength > maxTravelLength {
				maxTravelLength = mapTravelOption.travelLength
				maxTravelLengthRune = mapRune
				maxTravelLengthNewColorPathIndex = mapTravelOption.newColorPathIndex
			}
		}
		colorPathIndex = maxTravelLengthNewColorPathIndex
		part2TravelLength += maxTravelLength
		inputMap[maxTravelLengthRune] = inputMap[maxTravelLengthRune] - 1
		commandsExecuted--
	}
	fmt.Println("Part 2: ", part2TravelLength)
}

func convertInputToLetterMap(input string) map[rune]int {
	var result = make(map[rune]int)
	for _, currentRune := range input {
		result[currentRune] = result[currentRune] + 1
	}
	return result
}

func calculateTravelLengthForEachColor(remainingColors map[rune]int, colorPath string, colorPathIndex int) map[rune]TravelOption {
	var resultMap = make(map[rune]TravelOption)
	for _, currentRune := range colorPath {
		if remainingColors[currentRune] > 0 {
			currentRuneColorPathIndex, currentRuneTravelLength := travel(currentRune, colorPath, colorPathIndex)
			resultMap[currentRune] = TravelOption{currentRuneTravelLength, currentRuneColorPathIndex}

		}
	}
	return resultMap
}

func travel(travelDest rune, colorPath string, colorPathIndex int) (newColorPathIndex int, travelLength int) {
	travelLength = 0
	newColorPathIndex = colorPathIndex
	for {
		newColorPathIndex = (newColorPathIndex + 1) % len(colorPath)
		travelLength++
		if rune(colorPath[newColorPathIndex]) == travelDest {
			break
		}
	}
	return newColorPathIndex, travelLength
}
