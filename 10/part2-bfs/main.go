package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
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

func buildCoordString(coordGroup []Coord) string {
	var coordString strings.Builder
	for _, coord := range coordGroup {
		fmt.Fprintf(&coordString, "(%d,%d)", coord.x, coord.y)
	}

	return coordString.String()
}

func getValidNeighbors(current []Coord, diagram Diagram, visited map[string]bool) [][]Coord {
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
		key := buildCoordString(config)
		if !visited[key] {
			validNeighbors = append(validNeighbors, config)
		}
	}

	return validNeighbors
}

func main() {
	diagrams := getDiagrams("../maps.txt")

	counters := make([]int, len(diagrams))

	for i, diagram := range diagrams {
		var current [][]Coord
		var next [][]Coord
		counter := 0
		visited := make(map[string]bool)
		shelterString := ""

		for i, row := range diagram {
			var coordsSet []Coord
			var shelterConfig []Coord
			for j := range row {
				coords := Coord{x: j, y: i}
				if row[j] == '@' {
					coordsSet = append(coordsSet, coords)
				}
				if row[j] == 'S' {
					shelterConfig = append(shelterConfig, coords)
				}
			}

			if len(coordsSet) > 0 {
				current = append(current, coordsSet)
				visited[buildCoordString(coordsSet)] = true
			}

			if len(shelterConfig) > 0 {
				shelterString = buildCoordString(shelterConfig)
			}
		}
		fmt.Println("Starting:", current)
		fmt.Println("Ending:", shelterString)

	pathfinderLoop:
		for {
			for _, coordGroup := range current {
				neighbors := getValidNeighbors(coordGroup, diagram, visited)
				for _, neighbor := range neighbors {
					next = append(next, neighbor)
					neighborString := buildCoordString(neighbor)

					if neighborString == shelterString {
						counter++
						fmt.Printf("Found shelter in %d moves\n", counter)
						break pathfinderLoop
					}

					visited[buildCoordString(neighbor)] = true
				}
			}
			counter++

			if len(next) == 0 {
				log.Fatal("Out of moves")
			}

			fmt.Printf(
				"Steps: %d | Current states: %d | Visited states: %d\n",
				counter,
				len(current),
				len(visited),
			)
			current = next
			next = nil
		}

		counters[i] = counter
	}

	fmt.Println(counters)
	product := 1
	for _, c := range counters {
		product *= c
	}
	fmt.Println("Product:", product)
}
