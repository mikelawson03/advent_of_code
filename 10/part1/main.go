package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

type Coord struct {
	x int
	y int
}

type MovementDirection int

const (
	Up MovementDirection = iota
	Down
	Left
	Right
	NoDirection
)

type Diagram [][]byte

func pause() {
	fmt.Print("Press Enter to continue...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func getDiagrams(filename string) []Diagram {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(f)

	var diagram Diagram
	var diagrams []Diagram

	for scanner.Scan() {

		line := scanner.Text()
		if line == "" {
			if len(diagram) > 0 {
				diagrams = append(diagrams, diagram)
				diagram = nil

			}
			continue
		}

		diagram = append(diagram, []byte(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(diagram) > 0 {
		diagrams = append(diagrams, diagram)
	}

	return diagrams
}

func moveTile(current Coord, direction MovementDirection) Coord {
	switch direction {
	case Up:
		current.y--
	case Down:
		current.y++
	case Left:
		current.x--
	case Right:
		current.x++
	}

	return current
}

func getNeighbors(y, x int, diagram Diagram) map[MovementDirection]byte {
	neighbors := make(map[MovementDirection]byte)

	if y-1 >= 0 {
		neighbors[Up] = diagram[y-1][x]
	}

	if x-1 >= 0 {
		neighbors[Left] = diagram[y][x-1]
	}

	if y+1 < len(diagram) {
		neighbors[Down] = diagram[y+1][x]
	}

	if x+1 < len(diagram[0]) {
		neighbors[Right] = diagram[y][x+1]
	}

	return neighbors
}

func getMoves(startCoord Coord, entranceDirection MovementDirection, diagram Diagram) (moves []MovementDirection, shelterFound bool) {
	neighbors := getNeighbors(startCoord.y, startCoord.x, diagram)

	for neighbor := range neighbors {
		if neighbor != entranceDirection {
			switch neighbors[neighbor] {
			case 'S':
				return []MovementDirection{neighbor}, true
			case '.':
				moves = append(moves, neighbor)
			}
		}
	}

	return moves, false
}

func findPath(startCoord Coord, previousDirection MovementDirection, diagram Diagram) int {
	counter := 0
	current := startCoord
	oppositeDirections := map[MovementDirection]MovementDirection{
		Up:          Down,
		Down:        Up,
		Left:        Right,
		Right:       Left,
		NoDirection: NoDirection,
	}

movementLoop:
	for {
		moves, shelterFound := getMoves(current, oppositeDirections[previousDirection], diagram)
		if shelterFound {
			counter++
			break movementLoop
		}

		switch len(moves) {
		case 0:
			counter = -1
			break movementLoop
		case 1:
			newDirection := moves[0]
			current = moveTile(current, newDirection)
			previousDirection = newDirection

			counter++
		default:
			var possibleRoutesLength []int
			for _, move := range moves {
				newStart := moveTile(current, move)
				routeLength := findPath(newStart, move, diagram)
				if routeLength > 0 {
					possibleRoutesLength = append(possibleRoutesLength, routeLength)
				}
			}
			if len(possibleRoutesLength) > 0 {
				slices.Sort(possibleRoutesLength)
				counter += possibleRoutesLength[0] + 1
			} else {
				counter = -1
			}
			break movementLoop
		}
	}
	return counter
}

func printDiagram(diagram Diagram) {
	fmt.Println("----")
	for i, row := range diagram {
		for j := range row {
			fmt.Print(string(diagram[i][j]))
		}
		fmt.Print("\n")
	}
}

func main() {
	diagrams := getDiagrams("../maps.txt")

	var lengths []int

	for _, diagram := range diagrams {
		diagramLength := 0
		for i, row := range diagram {
			for j := range row {
				if row[j] == '@' {
					startCoord := Coord{x: j, y: i}
					distance := findPath(startCoord, NoDirection, diagram)
					diagramLength += distance
				}
			}

		}
		lengths = append(lengths, diagramLength)
	}

	fmt.Println("Lengths:", lengths)
	product := 1
	for _, length := range lengths {
		product *= length
	}

	fmt.Println("Product of lengths:", product)
}
