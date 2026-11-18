package main

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	utilities "github.com/bmocanu/coding-contests/go/utils"
)

func main() {
	var lines = make([]string, 1000)
	var _, err = utilities.ReadFileToStringArray("aoc_2015/day2_input.txt", lines[0:])
	if err != nil {
		log.Fatal("Failed to load input file", err)
	}

	var totalPaper = 0
	var totalRibbon = 0
	for _, line := range lines {
		dimensions := strings.Split(line, "x")
		var w, h, l int
		w, _ = strconv.Atoi(dimensions[0])
		h, _ = strconv.Atoi(dimensions[1])
		l, _ = strconv.Atoi(dimensions[2])
		var smallestArea = math.MaxInt
		if w*h < smallestArea {
			smallestArea = w * h
		}
		if w*l < smallestArea {
			smallestArea = w * l
		}
		if l*h < smallestArea {
			smallestArea = l * h
		}
		totalPaper += 2*w*h + 2*w*l + 2*l*h + smallestArea
		if w <= h {
			if h <= l {
				totalRibbon += 2*w + 2*h + w*h*l
			} else {
				totalRibbon += 2*w + 2*l + w*h*l
			}
		} else {
			if w <= l {
				totalRibbon += 2*h + 2*w + w*h*l
			} else {
				totalRibbon += 2*h + 2*l + w*h*l
			}
		}
	}

	fmt.Println("Part 1 solution: ", totalPaper)
	fmt.Println("Part 2 solution: ", totalRibbon)
}
