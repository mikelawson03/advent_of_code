package main

import (
	"bufio"
	"fmt"
	"log"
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

func main() {
	seed, pwStart, pwLength := getParameters("../test.txt")

	for i := 1; i < pwStart+pwLength; i++ {
		end := i + i - 1
		phrase := seed[i-1 : end]
		revPhrase := ""
		for _, letter := range phrase {
			revPhrase = string(letter) + revPhrase
		}
		seed += revPhrase
	}

	start := pwStart - 1
	end := start + pwLength
	fmt.Println(seed[start:end])

}
