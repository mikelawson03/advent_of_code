package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Point struct {
	X int
	Y int
}

func main() {
	f, err := os.Open("map.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	var treeMap []string
	var trees []Point
	rowNumber := 0

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		row := scanner.Text()
		treeMap = append(treeMap, row)
		for i, char := range row {
			if char == '#' {
				trees = append(trees, Point{
					X: i,
					Y: rowNumber,
				})
			}
		}

		rowNumber++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	squareCount := 0

	for i, a := range trees {
		for _, b := range trees[i+1:] {
			if b.X <= a.X {
				continue
			}

			xShift := b.X - a.X
			yShift := b.Y - a.Y

			x3 := b.X - yShift
			y3 := b.Y + xShift

			x4 := a.X - yShift
			y4 := a.Y + xShift

			if y3 >= len(treeMap) || x4 < 0 {
				continue
			}

			if treeMap[y3][x3] == '#' && treeMap[y4][x4] == '#' {
				squareCount++
			}
		}
	}

	fmt.Println(squareCount)
}
