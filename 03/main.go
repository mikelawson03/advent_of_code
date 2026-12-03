package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	f, err := os.Open("map.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	var treeMap []string

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		treeMap = append(treeMap, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	count := make(map[int][]int)
	fmt.Println(count)

	squareCount := 0

	for y1, row := range treeMap {
		for x1, char1 := range row {
			if char1 == '#' {
				for i, char2 := range row[x1+1:] {
					if char2 == '#' {

						x2 := x1 + i + 1
						y2 := y1 + i + 1

						if y2 > len(treeMap)-1 {
							break
						}
						if treeMap[y2][x1] == '#' && treeMap[y2][x2] == '#' {
							squareCount++
						}
					}
				}
			}
		}
	}

	fmt.Println(squareCount)
}
