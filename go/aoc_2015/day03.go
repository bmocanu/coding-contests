package main

import (
	"fmt"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main() {
	var input = utilities.ReadFileToString("aoc_2015/day03_input.txt")
	fmt.Println("Part 1:", executeDirections(input, 1))
	fmt.Println("Part 2:", executeDirections(input, 2))
}

func executeDirections(input string, nrOfSantas int) (visitedHouses int) {
	visitedHouses = 0
	var flex = utilities.FlexStruct{}
	flex.Init()

	var pointXArr = make([]int, nrOfSantas)
	var pointYArr = make([]int, nrOfSantas)
	flex.Point(0, 0)

	var santaIndex = 0
	for _, dirRune := range input {
		switch dirRune {
		case '^':
			pointYArr[santaIndex]--
		case 'v':
			pointYArr[santaIndex]++
		case '<':
			pointXArr[santaIndex]--
		case '>':
			pointXArr[santaIndex]++
		}
		flex.Point(pointXArr[santaIndex], pointYArr[santaIndex])
		santaIndex = (santaIndex + 1) % nrOfSantas
	}

	return flex.Size()
}
