package main

import (
	"fmt"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main2() {
	var lines [1000]string
	var _, _ = utilities.ReadFileToStringArray("aoc_2015/day1_input.txt", lines[0:])
	var floor = 0
	var basementPosition = 0
	for index, chr := range lines[0] {
		switch chr {
		case '(':
			floor++
		case ')':
			floor--
		}
		if floor == -1 && basementPosition == 0 {
			basementPosition = index
		}
	}
	fmt.Printf("Part 1 solution: %v\n", floor)
	fmt.Printf("Part 2 solution: %v\n", basementPosition+1)
}
