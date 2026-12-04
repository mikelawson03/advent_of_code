package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func getBarcodes(filename string) []string {
	var barcodes []string

	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		barcodes = append(barcodes, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return barcodes
}

func getStrippedBarcode(barcodes []string) []string {
	var strippedBarcode strings.Builder
	var strippedSlice []string

	for _, barcode := range barcodes {
		strippedBarcode.WriteString(barcode)
	}

	strippedSlice = append(strippedSlice, strippedBarcode.String())
	return strippedSlice
}

func testPatternLength(barcode string, pattern []rune, patternLength int) bool {
	for i, color := range barcode {
		if color == '?' {
			continue
		}

		patternIndex := i % patternLength

		if pattern[patternIndex] == 0 {
			pattern[patternIndex] = color
			continue
		}

		if pattern[patternIndex] != color {
			return false
		}

	}

	return true
}

func getPatternLength(barcodes []string) int {
	totalPatternLength := 0

	for _, barcode := range barcodes {
		patternLength := 1
		patternValid := false

		for !patternValid {
			pattern := make([]rune, patternLength)
			patternValid = testPatternLength(barcode, pattern, patternLength)
			if !patternValid {
				patternLength++
			}
		}

		totalPatternLength += patternLength
	}

	return totalPatternLength
}

func main() {

	barcodes := getBarcodes("barcodes.txt")
	strippedBarcode := getStrippedBarcode(barcodes)

	totalPatternLength := getPatternLength(barcodes)
	totalStrippedPatternLength := getPatternLength(strippedBarcode)

	fmt.Println("Individual barcodes:", totalPatternLength)
	fmt.Println("Stripped barcode:", totalStrippedPatternLength)
}
