package main

import (
	"fmt"
	"time"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main4() {
	defer utilities.TimeTrack(time.Now(), "day04")
	var inputLines = make([]string, 4000)
	var inputLinesCount = utilities.ReadFileToStringArray("aoc_2026/day04_input.txt", inputLines[0:])

	var part1InstructionsCount = 0
	var concatenatedBarcode = make([]rune, 0)
	for _, line := range inputLines[0:inputLinesCount] {
		var barcode = []rune(line)
		part1InstructionsCount += calculateMinInstructionCount(barcode)
		concatenatedBarcode = append(concatenatedBarcode, barcode...)
	}

	fmt.Println("Part 1:", part1InstructionsCount)
	fmt.Println("Part 2:", calculateMinInstructionCount(concatenatedBarcode))
}

func calculateMinInstructionCount(barcode []rune) int {
	for maskCount := 1; maskCount <= len(barcode); maskCount++ {
		if canMaskMatchTheBarcode(barcode[0:maskCount], barcode) {
			return maskCount
		}
	}
	return len(barcode)
}

func canMaskMatchTheBarcode(mask []rune, barcode []rune) bool {
	var maskCopy = make([]rune, len(mask))
	copy(maskCopy, mask)
	for barcodeIndex := range barcode {
		var maskIndex = barcodeIndex % len(maskCopy)
		if barcode[barcodeIndex] != '?' {
			if maskCopy[maskIndex] == '?' {
				maskCopy[maskIndex] = barcode[barcodeIndex]
			} else if barcode[barcodeIndex] != maskCopy[maskIndex] {
				return false
			}
		}
	}
	return true
}
