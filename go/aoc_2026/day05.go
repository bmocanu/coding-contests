package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

const (
	opDigit     = 1
	opMultiply  = 2
	opDivide    = 3
	opReplace   = 4
	opOctal     = 8
	opBackspace = 9
)

type Button struct {
	opType int
	digit1 int
	digit2 int
}

func main() {
	defer utilities.TimeTrack(time.Now(), "day05")
	var input = utilities.ReadFileToString("aoc_2026/day05_input.txt")
	var buttons = convertInputToButtons(input)

	var part1Sum = part2SmartGeneric(buttons, 3, math.MaxInt)
	fmt.Println("Part 1: ", part1Sum)

	var part2Sum = part2SmartGeneric(buttons, math.MaxInt, 9999)
	fmt.Println("Part 2: ", part2Sum)
}

func part2SmartGeneric(buttons []Button, roundLimit int, displayLimit int) int {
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

func convertInputToButtons(input string) []Button {
	var fragments = strings.Split(input, " ")
	var buttons = make([]Button, len(fragments))
	for index, fragment := range fragments {
		var newButton = Button{}
		var fragmentContent = strings.TrimSpace(fragment[1 : len(fragment)-1])

		if fragmentContent == "bksp" {
			newButton.opType = opBackspace
		} else if fragmentContent == "oct" {
			newButton.opType = opOctal
		} else if strings.HasPrefix(fragmentContent, "/") {
			newButton.opType = opDivide
			newButton.digit1, _ = strconv.Atoi(fragmentContent[1:])
		} else if strings.HasPrefix(fragmentContent, "*") {
			newButton.opType = opMultiply
			newButton.digit1, _ = strconv.Atoi(fragmentContent[1:])
		} else if strings.Contains(fragmentContent, "->") {
			newButton.opType = opReplace
			newButton.digit1, _ = strconv.Atoi(fragmentContent[0:1])
			newButton.digit2, _ = strconv.Atoi(fragmentContent[3:])
		} else {
			newButton.opType = opDigit
			newButton.digit1, _ = strconv.Atoi(fragmentContent)
		}
		buttons[index] = newButton
	}
	return buttons
}

func executeButton(button Button, inputNr int) (outputNr int) {
	switch button.opType {
	case opDigit:
		outputNr = inputNr*10 + button.digit1
	case opMultiply:
		outputNr = inputNr * button.digit1
	case opDivide:
		outputNr = inputNr / button.digit1
	case opReplace:
		outputNr = 0
		if inputNr == 0 && button.digit1 == 0 {
			outputNr = button.digit2
		} else {
			for powerOfTen := 0; inputNr > 0; powerOfTen++ {
				var currentDigit = inputNr % 10
				if currentDigit == button.digit1 {
					currentDigit = button.digit2
				}
				outputNr += int(math.Pow10(powerOfTen)) * currentDigit
				inputNr /= 10
			}
		}
	case opOctal:
		outputNr, _ = strconv.Atoi(strconv.FormatInt(int64(inputNr), 8))
	case opBackspace:
		outputNr = inputNr / 10
	}
	return outputNr
}
