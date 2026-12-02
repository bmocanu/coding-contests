package utils

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func ReadFileToIntArray(fileName string, array []int) int {
	fileDesc, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Failed to open input file:", fileName, err)
		panic(err)
	}
	defer fileDesc.Close()

	var numbersLen = 0
	var number int
	for {
		_, err := fmt.Fscanf(fileDesc, "%d\n", &number)
		if err != nil {
			if err == io.EOF {
				return numbersLen
			}
			fmt.Println("Failed to parse integers from input file:", fileName, err)
			panic(err)
		}
		array[numbersLen] = number
		numbersLen++
	}
}

func ReadFileToString(fileName string) string {
	var fileContent, err = os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Failed to read input file:", fileName, err)
		panic(err)
	}
	return string(fileContent)
}

func ReadFileToStringArray(fileName string, array []string) int {
	fileDesc, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Failed to open input file:", fileName, err)
		panic(err)
	}
	defer fileDesc.Close()

	var linesLen = 0
	var scanner = bufio.NewScanner(fileDesc)
	for scanner.Scan() {
		array[linesLen] = scanner.Text()
		linesLen++
	}

	err = scanner.Err()
	if err != nil {
		fmt.Println("Failed to read lines from input file:", fileName, err)
		panic(err)
	}

	return linesLen
}

func SplitCsvStringToIntArray(csvString string, targetArray []int) int {
	var stringSplits = strings.Split(csvString, ",")
	for stringSplitsIndex := range stringSplits {
		var parsedInt, err = strconv.ParseInt(stringSplits[stringSplitsIndex], 10, 0)
		if err != nil {
			fmt.Printf("Failed to parse string to int: [%s]", stringSplits[stringSplitsIndex])
		} else {
			targetArray[stringSplitsIndex] = int(parsedInt)
		}
	}
	return len(stringSplits)
}

type stringLineHandler func(string)

func StreamFileAsStringLines(fileName string, handler stringLineHandler) error {
	fileDesc, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer fileDesc.Close()

	var scanner = bufio.NewScanner(fileDesc)
	for scanner.Scan() {
		handler(scanner.Text())
	}

	err = scanner.Err()
	if err != nil {
		return err
	}

	return nil
}

func ScanString(content string, format string, a ...interface{}) {
	_, err := fmt.Sscanf(content, format, a...)
	if err != nil {
		fmt.Println("Failed to parse string content: "+content, err)
		return
	}
}

func RepeatString(str string, count int) string {
	var result = ""
	for index := 0; index < count; index++ {
		result = result + str
	}
	return result
}

func CantorPairingValue(a1 int, a2 int) int {
	return (a1+a2)*(a1+a2+1)/2 + a2
}

func GetDirDeltaByStringUDLR(command string) (int, int) {
	var dirX = 0
	var dirY = 0
	switch command {
	case "L":
		dirX = -1
	case "R":
		dirX = 1
	case "U":
		dirY = -1
	case "D":
		dirY = 1
	default:
		fmt.Printf("Error: invalid command for delta direction [%s]", command)
	}
	return dirX, dirY
}

func ReadFileToDigitsArray(fileName string) []int {
	var fileContent = ReadFileToString(fileName)
	var resultArray = make([]int, len(fileContent))
	for index := 0; index < len(fileContent); index++ {
		resultArray[index] = int(fileContent[index] - 48)
	}
	return resultArray
}

func SplitCsvStringToFlexibleArray(csvString string) *FlexArray {
	var stringSplits = strings.Split(csvString, ",")
	var array = new(FlexArray)
	array.Init()
	for stringSplitsIndex := range stringSplits {
		var parsedInt, err = strconv.ParseInt(stringSplits[stringSplitsIndex], 10, 0)
		if err != nil {
			fmt.Printf("Failed to parse string to int: [%s]", stringSplits[stringSplitsIndex])
		} else {
			array.Set(stringSplitsIndex, int(parsedInt))
		}
	}
	return array
}

func Spaces(count int) string {
	var result = ""
	for index := 0; index < count; index++ {
		result += " "
	}
	return result
}

func InitIntMatrix2D(width int, height int, value int) [][]int {
	var matrix = make([][]int, width)
	for x := 0; x < width; x++ {
		matrix[x] = make([]int, height)
		for y := 0; y < height; y++ {
			matrix[x][y] = value
		}
	}
	return matrix
}

func PrintArray(array []int, padding int) {
	fmt.Println()
	fmt.Println("-----------------------------------------")
	for index := 0; index < len(array); index++ {
		fmt.Printf("%"+strconv.Itoa(padding)+"d", array[index])
	}
	fmt.Println()
	fmt.Println("-----------------------------------------")
}

// PrintMatrix prints the given matrix with a custom character mapping for the values.
// CharMapping = a CSV of key-Value items, to define the mapping when printing the content
// "0, ,1,#" will result in all zeroes being printed as spaces, and all ones being printed as #
func PrintMatrix(matrix [][]int, charMapping string) {
	fmt.Println("-----------------------------------------")
	var charMap = make(map[int]string)
	if len(charMapping) > 0 {
		var charMappingFragments = strings.Split(charMapping, ",")
		for index := 0; index < len(charMappingFragments); index += 2 {
			var leftValue, _ = strconv.Atoi(charMappingFragments[index])
			charMap[leftValue] = charMappingFragments[index+1]
		}
	}
	for y := 0; y < len(matrix[0]); y++ {
		for x := 0; x < len(matrix); x++ {
			var char, charFound = charMap[matrix[x][y]]
			if charFound {
				fmt.Printf("%s", char)
			} else {
				fmt.Printf("%d", matrix[x][y])
			}
		}
		fmt.Println()
	}
	fmt.Println("-----------------------------------------")
}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func StringToDigitsArray(s string) []int {
	var digits = make([]int, len(s))
	for index := range digits {
		var digit, _ = strconv.Atoi(string(s[index]))
		digits[index] = digit
	}
	return digits
}

func TimeTrack(start time.Time, name string) {
	elapsedDuration := time.Since(start)
	fmt.Printf("%s took %s\n", name, elapsedDuration)
}

func PackedIndex(nr1 int, nr2 int) int {
	return nr1*100000 + nr2
}

func Part1FromPackedIndex(index int) int {
	return index / 100000
}

func Part2FromPackedIndex(index int) int {
	return index % 100000
}
