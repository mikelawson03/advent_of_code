package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"
)

func pause() {
	fmt.Print("Press Enter to continue...")
	bufio.NewReader(os.Stdin).ReadString('\n')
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

type State struct {
	positions []Coord
	gScore    int
	fScore    int
}

type PriorityQueue []State

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].fScore < pq[j].fScore
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	state := x.(State)
	*pq = append(*pq, state)
}

func (pq *PriorityQueue) Pop() any {
	p := *pq
	end := p.Len() - 1
	state := p[end]

	p[end] = State{}
	*pq = p[0:end]

	return state
}

type Diagram [][]byte

func buildCoordString(coordGroup []Coord) string {
	var coordString strings.Builder
	for _, coord := range coordGroup {
		fmt.Fprintf(&coordString, "(%d,%d)", coord.x, coord.y)
	}

	return coordString.String()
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

func getMoves(startCoord Coord, entranceDirection MovementDirection, diagram Diagram) (moves []MovementDirection, shelterFound bool) {
	neighbors := getNeighbors(startCoord.y, startCoord.x, diagram)

	for neighbor := range neighbors {
		if neighbor != entranceDirection {
			switch neighbors[neighbor] {
			case 'S':
				return []MovementDirection{neighbor}, true
			case '.', '@':
				moves = append(moves, neighbor)
			}
		}
	}

	return moves, false
}

func getValidNeighbors(current []Coord, diagram Diagram) [][]Coord {
	var validNeighbors [][]Coord

	directions := []MovementDirection{Up, Down, Left, Right}

	for _, direction := range directions {
		var config []Coord

		for _, coord := range current {
			next := moveTile(coord, direction)

			if next.y >= 0 && next.y < len(diagram) && next.x >= 0 && next.x < len(diagram[next.y]) && diagram[next.y][next.x] != '#' {
				config = append(config, next)
			} else {
				config = append(config, coord)
			}
		}
		validNeighbors = append(validNeighbors, config)
	}

	return validNeighbors
}

func findPath(startCoord Coord, previousDirection MovementDirection, diagram Diagram) int {
	if diagram[startCoord.y][startCoord.x] == 'S' {
		return 0
	}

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

func calculateHeuristic(config []Coord, diagram Diagram) int {
	maxDistance := 0

	for _, coord := range config {
		d := findPath(coord, NoDirection, diagram)

		if d == -1 {
			log.Fatalf("Unable to find shelter from %v", coord)
		}

		maxDistance = max(maxDistance, d)
	}

	return maxDistance
}

func main() {
	start := time.Now()
	diagrams := getDiagrams("../maps.txt")
	counters := make([]int, len(diagrams))

	for i, diagram := range diagrams {
		var botConfig []Coord
		var shelterConfig []Coord
		counter := 0
		bestScores := make(map[string]int)
		for i, row := range diagram {
			for j := range row {
				coords := Coord{x: j, y: i}
				if row[j] == '@' {
					botConfig = append(botConfig, coords)
				}

				if row[j] == 'S' {
					shelterConfig = append(shelterConfig, coords)
				}
			}
		}

		hScore := calculateHeuristic(botConfig, diagram)

		state := State{
			positions: botConfig,
			gScore:    0,
			fScore:    hScore,
		}

		var pq PriorityQueue
		heap.Init(&pq)
		heap.Push(&pq, state)

		botString := buildCoordString(botConfig)
		shelterString := buildCoordString(shelterConfig)

		bestScores[botString] = 0

		for pq.Len() > 0 {
			current := heap.Pop(&pq).(State)

			key := buildCoordString(current.positions)

			if current.gScore > bestScores[key] {
				continue
			}

			if key == shelterString {
				counter = current.gScore
				break
			}

			neighbors := getValidNeighbors(current.positions, diagram)

			for _, neighbor := range neighbors {
				newKey := buildCoordString(neighbor)
				newGScore := current.gScore + 1

				score, ok := bestScores[newKey]

				if ok && newGScore >= score {
					continue
				}

				hScore := calculateHeuristic(neighbor, diagram)
				fScore := newGScore + hScore

				bestScores[newKey] = newGScore

				state := State{
					positions: neighbor,
					gScore:    newGScore,
					fScore:    fScore,
				}

				heap.Push(&pq, state)

				// fmt.Println("Queue:", pq)
				// fmt.Println("Scores:", bestScores)
				// fmt.Println("\n")
				// pause()
			}
		}
		counters[i] = counter
	}
	product := 1
	for _, c := range counters {
		product *= c
	}

	fmt.Println("Product:", product)
	fmt.Printf("Elapsed: %v\n", time.Since(start))
}
