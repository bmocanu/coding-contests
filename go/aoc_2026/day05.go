package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main() {
	defer utilities.TimeTrack(time.Now(), "day05")
	var input = utilities.ReadFileToString("aoc_2026/day05_input.txt")
	var buttons = convertInputToButtons(input)

	var part1Sum = part2SmartGeneric(buttons, 3, math.MaxInt)
	fmt.Println("Part 1: ", part1Sum)

	var part2Sum = part2SmartGeneric(buttons, math.MaxInt, 9999)
	fmt.Println("Part 2: ", part2Sum)
}

func part2SmartGeneric(buttons []string, roundLimit int, displayLimit int) int {
	var generatedNrsMap = make(map[int]struct{})
	var generatedNrsArray = []int{0}
	var outputSum = 0

	generatedNrsMap[0] = struct{}{}

	var oldIndex = 0
	for range roundLimit {
		var newIndex = len(generatedNrsArray) - 1
		if newIndex < oldIndex {
			break
		}
		for currentIndex := oldIndex; currentIndex <= newIndex; currentIndex++ {
			for buttonIndex := range buttons {
				var newOutput = executeButton(buttons[buttonIndex], generatedNrsArray[currentIndex])
				if newOutput <= displayLimit {
					var _, outputExists = generatedNrsMap[newOutput]
					if !outputExists {
						generatedNrsArray = append(generatedNrsArray, newOutput)
						generatedNrsMap[newOutput] = struct{}{}
						outputSum += newOutput
					}
				}
			}
		}
		oldIndex = newIndex + 1
	}
	return outputSum
}

func convertInputToButtons(input string) []string {
	var fragments = strings.Split(input, " ")
	var buttons = make([]string, len(fragments))
	for index, fragment := range fragments {
		buttons[index] = strings.TrimSpace(fragment[1 : len(fragment)-1])
	}
	return buttons
}

func executeButton(button string, inputNr int) (outputNr int) {
	if button == "bksp" {
		outputNr = inputNr / 10
	} else if button == "oct" {
		outputNr, _ = strconv.Atoi(strconv.FormatInt(int64(inputNr), 8))
	} else if strings.HasPrefix(button, "/") {
		var nrToDivideBy, _ = strconv.Atoi(button[1:])
		outputNr = inputNr / nrToDivideBy
	} else if strings.HasPrefix(button, "*") {
		var nrToMultiplyBy, _ = strconv.Atoi(button[1:])
		outputNr = inputNr * nrToMultiplyBy
	} else if strings.Contains(button, "->") {
		var fromDigit, _ = strconv.Atoi(button[0:1])
		var toDigit, _ = strconv.Atoi(button[3:])
		outputNr = 0
		if inputNr == 0 && fromDigit == 0 {
			outputNr = toDigit
		} else {
			for powerOfTen := 0; inputNr > 0; powerOfTen++ {
				var currentDigit = inputNr % 10
				if currentDigit == fromDigit {
					currentDigit = toDigit
				}
				outputNr += int(math.Pow10(powerOfTen)) * currentDigit
				inputNr /= 10
			}
		}
	} else {
		var digit, _ = strconv.Atoi(button)
		outputNr = inputNr*10 + digit
	}
	return outputNr
}
