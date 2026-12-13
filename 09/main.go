package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	Top    = 1
	Right  = 2
	Bottom = 3
	Left   = 5
)

const (
	TopConnections    = "7|F"
	RightConnections  = "J-7"
	BottomConnections = "J|L"
	LeftConnections   = "L-F"
)

type Coord struct {
	x int
	y int
}

type TraversalResult int

const (
	Inconclusive TraversalResult = iota
	PrematureLoop
	InvalidConnections
	CompleteCircuit
)

func printGrid(grid [][]byte) {
	for i, row := range grid {
		for j := range row {
			fmt.Print(string(grid[i][j]))
		}
		fmt.Print("\n")
	}
}

func copyGrid(grid [][]byte) [][]byte {
	newGrid := make([][]byte, len(grid))

	for i, row := range grid {
		newGrid[i] = make([]byte, len(row))

		copy(newGrid[i], row)
	}

	return newGrid
}

func countTiles(grid [][]byte) (int, int) {
	tileCount := 0
	resolvedTiles := 0
	for _, row := range grid {
		for _, tile := range row {
			if tile != '#' {
				tileCount++
				if tile != '.' {
					resolvedTiles++
				}
			}
		}
	}
	return tileCount, resolvedTiles
}

func parseDiagram(filename string) [][]byte {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(f)

	var grid [][]byte

	for scanner.Scan() {
		row := []byte(scanner.Text())
		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return grid
}

func checkConnection(tile string, direction int) string {
	switch {
	case tile == ".":
		return "possible"
	case (direction == Top && strings.Contains(TopConnections, tile)) ||
		(direction == Right && strings.Contains(RightConnections, tile)) ||
		(direction == Left && strings.Contains(LeftConnections, tile)) ||
		(direction == Bottom && strings.Contains(BottomConnections, tile)):
		return "mandatory"
	default:
		return ""
	}
}

func getNeighbors(y, x int, grid [][]byte) map[int]string {
	neighbors := make(map[int]string)

	if y-1 >= 0 {
		neighbors[Top] = string(grid[y-1][x])
	}
	if x-1 >= 0 {
		neighbors[Left] = string(grid[y][x-1])
	}

	if y+1 < len(grid) {
		neighbors[Bottom] = string(grid[y+1][x])
	}

	if x+1 < len(grid) {
		neighbors[Right] = string(grid[y][x+1])
	}

	return neighbors
}

func checkTile(y, x int, grid [][]byte) ([]int, []int) {
	var mandatory []int
	var possible []int

	if string(grid[y][x]) == "." {
		neighbors := getNeighbors(y, x, grid)

		for direction, tile := range neighbors {
			res := checkConnection(tile, direction)

			switch res {
			case "mandatory":
				mandatory = append(mandatory, direction)
			case "possible":
				possible = append(possible, direction)
			}
		}
	}

	return mandatory, possible
}

func getPossibleTraces(mandatory, possible []int) []int {
	var possibleTraces []int

	switch {
	case len(mandatory) == 2:
		sum := mandatory[0] + mandatory[1]
		possibleTraces = append(possibleTraces, sum)
	case len(mandatory) == 1 && len(possible) > 0:
		for i := range possible {
			sum := mandatory[0] + possible[i]
			possibleTraces = append(possibleTraces, sum)
		}
	case len(mandatory) == 0 && len(possible) > 1:
		for i, p1 := range possible {
			for _, p2 := range possible[i+1:] {
				sum := p1 + p2
				possibleTraces = append(possibleTraces, sum)
			}
		}
	}
	return possibleTraces
}

func getNextTile(current Coord, direction int) Coord {
	switch direction {
	case Top:
		current.y--
	case Bottom:
		current.y++
	case Left:
		current.x--
	case Right:
		current.x++
	}

	return current
}

func traverseBoard(startCoord Coord,
	trace int,
	previousDirection int,
	grid [][]byte,
	traceShapes map[int]byte,
	oppositeDirections map[int]int) TraversalResult {

	traceValues := map[byte]int{
		'J': 6,
		'L': 3,
		'|': 4,
		'-': 7,
		'7': 8,
		'F': 5,
	}

	tileCount, _ := countTiles(grid)
	tilesTraversed := 1
	current := startCoord

	for {
		nextDirection := trace - previousDirection
		current = getNextTile(current, nextDirection)
		previousDirection = oppositeDirections[nextDirection]

		if current == startCoord {
			if tilesTraversed == tileCount {
				return CompleteCircuit
			} else {
				return PrematureLoop
			}
		}

		currentTile := grid[current.y][current.x]
		if currentTile == '.' {
			mandatory, possible := checkTile(current.y, current.x, grid)
			possibilities := getPossibleTraces(mandatory, possible)
			if len(possibilities) == 0 {
				return InvalidConnections
			}
			if len(possibilities) > 1 {
				return Inconclusive
			}
			if len(possibilities) == 1 {
				trace = possibilities[0]
				grid[current.y][current.x] = traceShapes[trace]
			}
		} else {
			trace = traceValues[currentTile]
		}
		tilesTraversed++

	}
}

func main() {
	grid := parseDiagram("diagram.txt")

	traceShapes := map[int]byte{
		Top + Left:     'J',
		Top + Right:    'L',
		Top + Bottom:   '|',
		Left + Right:   '-',
		Left + Bottom:  '7',
		Right + Bottom: 'F',
	}

	oppositeDirections := map[int]int{
		Top:    Bottom,
		Bottom: Top,
		Left:   Right,
		Right:  Left,
	}

	baseShapeTime := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	tileCount, resolvedTiles := countTiles(grid)
	newTraceFound := true
	newTestResolved := true

	for resolvedTiles < tileCount && (newTraceFound || newTestResolved) {
		newTraceFound = true
		newTestResolved = false
		for newTraceFound {
			newTraceFound = false
			for i, row := range grid {
				for j := range row {
					mandatory, possible := checkTile(i, j, grid)
					possibilities := getPossibleTraces(mandatory, possible)
					if len(possibilities) == 1 {
						grid[i][j] = traceShapes[possibilities[0]]
						resolvedTiles++
						newTraceFound = true
					}
				}
			}
		}

	trial:
		for i, row := range grid {
			for j := range row {
				if row[j] == '.' {
					mandatory, possible := checkTile(i, j, grid)
					if len(mandatory) == 1 && len(possible) > 1 {
						previousDirection := mandatory[0]
						possibilities := getPossibleTraces(mandatory, possible)

						var candidates []int

						for _, trace := range possibilities {
							testGrid := copyGrid(grid)
							startCoord := Coord{x: j, y: i}

							testGrid[i][j] = traceShapes[trace]

							res := traverseBoard(startCoord, trace, previousDirection, testGrid, traceShapes, oppositeDirections)
							switch res {
							case Inconclusive:
								candidates = append(candidates, trace)
							case PrematureLoop:
								continue
							case InvalidConnections:
								continue
							case CompleteCircuit:
								grid[i][j] = traceShapes[trace]
								newTestResolved = true
								break trial
							}

						}
						if len(candidates) == 1 {
							grid[i][j] = traceShapes[candidates[0]]
							newTestResolved = true
							break trial
						}
					}
				}
			}
		}
	}

	printTime := 0
	for i, row := range grid {
		for j := range row {
			if grid[i][j] != '#' && grid[i][j] != '.' {
				printTime += baseShapeTime[grid[i][j]] * (1 + i + 1000*(j))
			}
		}
	}
	fmt.Println("Print time:", printTime)

}
