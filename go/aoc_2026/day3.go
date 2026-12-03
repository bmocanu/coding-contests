package main

import (
	"fmt"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

const (
	typeSoil = 0
	typeTree = 1
)

func main() {
	defer utilities.TimeTrack(time.Now(), "Main")
	var fileLines = make([]string, 200)
	var fileLineCount = utilities.ReadFileToStringArray("aoc_2026/day3_input.txt", fileLines[0:])
	var flex = utilities.FlexStruct{}
	flex.Init()
	flex.Parse(fileLines[0:fileLineCount], fmt.Sprintf("#,%d,.,%d", typeTree, typeSoil))
	flex.PrintByType("0,.,1,#", 0)

	fmt.Println("Part 1: ", countSquares(&flex, false))
	fmt.Println("Part 2: ", countSquares(&flex, true))
}

func countSquares(flex *utilities.FlexStruct, allowRotation bool) int {
	var squareCount = 0
	for _, point := range flex.AllPointsByType(typeTree) {
		for otherX := point.X + 1; otherX < flex.Width(); otherX++ {
			var yLimit = point.Y + 1
			if allowRotation {
				yLimit = flex.Height()
			}
			for otherY := point.Y; otherY < yLimit; otherY++ {
				var otherPoint = flex.Point(otherX, otherY)
				if otherPoint != point && otherPoint.Type == typeTree {
					var deltaX = otherPoint.X - point.X
					var deltaY = otherPoint.Y - point.Y
					if flex.Point(otherX-deltaY, otherY+deltaX).Type == typeTree &&
						flex.Point(otherX-deltaY-deltaX, otherY+deltaX-deltaY).Type == typeTree {
						squareCount++
					}
				}
			}
		}
	}
	return squareCount
}
