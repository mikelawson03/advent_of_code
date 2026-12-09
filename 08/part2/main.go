package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func getParameters(filename string) (string, int, int) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)
	seed := ""
	var pwStart int
	var pwLength int

	for scanner.Scan() {
		input := scanner.Text()
		switch {
		case strings.HasPrefix(input, "Seed: "):
			seed = strings.TrimPrefix(input, "Seed: ")
		case strings.HasPrefix(input, "Password start: "):
			pwStart, err = strconv.Atoi(strings.TrimPrefix(input, "Password start: "))
			if err != nil {
				log.Fatal(err)
			}
		case strings.HasPrefix(input, "Password length: "):
			pwLength, err = strconv.Atoi(strings.TrimPrefix(input, "Password length: "))
		default:
			log.Fatal("invalid input")
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return seed, pwStart, pwLength
}

func calculateLetterIdx(pwStart, offset int, seed string) int {
	p := pwStart + offset
	seedLength := len(seed)

	pos := seedLength + 1

	for pos > seedLength {
		n := int(math.Ceil((math.Sqrt(1+8*float64(p-seedLength)) - 1) / 2))
		l := seedLength + n*(n+1)/2
		pos = l + n - p
		p = pos
	}
	return pos
}

func main() {
	seed, pwStart, pwLength := getParameters("../input.txt")

	pwStart += 100000000000000

	result := ""

	for i := range pwLength {
		seedIdx := calculateLetterIdx(pwStart, i, seed) - 1
		result += string(seed[seedIdx])
	}

	fmt.Println(result)
}
