package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Coord struct {
	x int
	y int
}

type Instruction struct {
	operation   string
	coordinates Coord
	nodes       []string
}

func getInstructions(filename string) []string {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	var instructions []string

	for scanner.Scan() {
		instructions = append(instructions, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// instructions := []string{
	// 	"A is at 100,100",
	// 	"B is between A and C",
	// 	"C is +44,+44 from A",
	// 	"A is between D and C",
	// 	"A is between B and E",
	// 	"G is between B and E",
	// 	"F is between B and E",
	// }
	return instructions
}

func parseInstruction(instruction string) Instruction {
	switch {
	case strings.Contains(instruction, "at "):
		op := "at"
		splitInstruction := strings.Split(instruction, " is at ")
		nodes := []string{splitInstruction[0]}

		coords := parseCoordinates(splitInstruction[1])

		return Instruction{
			operation:   op,
			coordinates: coords,
			nodes:       nodes,
		}
	case strings.Contains(instruction, " from "):
		op := "from"
		nodes := make([]string, 2)

		splitInstruction := strings.Split(instruction, " is ")
		nodes[0] = splitInstruction[0]

		splitInstruction = strings.Split(splitInstruction[1], " from ")

		coords := parseCoordinates(splitInstruction[0])
		nodes[1] = splitInstruction[1]

		return Instruction{
			operation:   op,
			coordinates: coords,
			nodes:       nodes,
		}
	case strings.Contains(instruction, "between "):
		op := "between"
		nodes := make([]string, 3)

		splitInstruction := strings.Split(instruction, " is between ")

		nodes[0] = splitInstruction[0]

		splitInstruction = strings.Split(splitInstruction[1], " and ")
		nodes[1] = splitInstruction[0]
		nodes[2] = splitInstruction[1]

		return Instruction{
			operation: op,
			nodes:     nodes,
		}

	default:
		log.Fatalf("Unrecognized instruction: %s", instruction)
		return Instruction{}
	}
}

func parseCoordinates(coords string) Coord {
	coordsSlice := strings.Split(coords, ",")
	if len(coordsSlice) < 2 {
		log.Fatal("invalid coords: ", coordsSlice)
	}

	x, err := strconv.Atoi(coordsSlice[0])
	if err != nil {
		log.Fatal(err)
	}
	y, err := strconv.Atoi(coordsSlice[1])
	if err != nil {
		log.Fatal(err)
	}

	return Coord{
		x: x,
		y: y,
	}
}

func canResolve(nodes []string, knownCoordinates map[string]Coord) (int, bool) {
	missingNodeIdx := 0
	missingCount := 0

	for i, node := range nodes {
		if _, ok := knownCoordinates[node]; !ok {
			if missingCount > 0 {
				return 0, false
			}
			missingNodeIdx = i
			missingCount++
		}
	}

	if missingCount == 1 {
		return missingNodeIdx, true
	}

	return -1, false
}

func resolveInstruction(instruction Instruction, missingNodeIdx int, knownCoordinates map[string]Coord) Coord {
	switch instruction.operation {
	case "at":
		knownCoordinates[instruction.nodes[missingNodeIdx]] = instruction.coordinates
	case "from":
		var x, y int
		missingNode := instruction.nodes[missingNodeIdx]
		if missingNodeIdx == 0 {
			known := knownCoordinates[instruction.nodes[1]]
			x = known.x + instruction.coordinates.x
			y = known.y + instruction.coordinates.y
		}

		if missingNodeIdx == 1 {
			known := knownCoordinates[instruction.nodes[0]]
			x = known.x - instruction.coordinates.x
			y = known.y - instruction.coordinates.y
		}
		knownCoordinates[missingNode] = Coord{
			x: x,
			y: y,
		}

		return knownCoordinates[missingNode]
	case "between":

		if missingNodeIdx == 0 {
			known1 := knownCoordinates[instruction.nodes[1]]
			known2 := knownCoordinates[instruction.nodes[2]]

			knownCoordinates[instruction.nodes[missingNodeIdx]] = Coord{
				x: (known1.x + known2.x) / 2,
				y: (known1.y + known2.y) / 2,
			}
			return knownCoordinates[instruction.nodes[missingNodeIdx]]
		}
		if missingNodeIdx == 1 || missingNodeIdx == 2 {
			middle := knownCoordinates[instruction.nodes[0]]
			var end Coord
			if missingNodeIdx == 1 {
				end = knownCoordinates[instruction.nodes[2]]
			} else {
				end = knownCoordinates[instruction.nodes[1]]
			}

			xShift := end.x - middle.x
			yShift := end.y - middle.y

			knownCoordinates[instruction.nodes[missingNodeIdx]] = Coord{
				x: middle.x - xShift,
				y: middle.y - yShift,
			}
			return knownCoordinates[instruction.nodes[missingNodeIdx]]
		}
	}
	return Coord{}
}

func findEquivalences(instructions []Instruction) map[string][]string {
	equivalenceMap := make(map[string][]string)
	for _, instruction1 := range instructions {
		if instruction1.operation == "between" {
			nodes1 := instruction1.nodes
			for _, instruction2 := range instructions {
				if instruction2.operation == "between" {
					nodes2 := instruction2.nodes
					if nodes1[0] != nodes2[0] &&
						((nodes1[1] == nodes2[1] && nodes1[2] == nodes2[2]) ||
							(nodes1[2] == nodes2[1] && nodes1[1] == nodes2[2])) {
						equivalenceMap[nodes1[0]] = append(equivalenceMap[nodes1[0]], nodes2[0])

					}
					if nodes1[0] == nodes2[0] {
						if nodes1[1] == nodes2[1] && nodes1[2] != nodes2[2] {
							equivalenceMap[nodes1[2]] = append(equivalenceMap[nodes1[2]], nodes2[2])
						}
						if nodes1[1] == nodes2[2] && nodes1[2] != nodes2[1] {
							equivalenceMap[nodes1[2]] = append(equivalenceMap[nodes1[2]], nodes2[1])
						}
						if nodes1[2] == nodes2[1] && nodes1[1] != nodes2[2] {
							equivalenceMap[nodes1[1]] = append(equivalenceMap[nodes1[1]], nodes2[2])
						}
						if nodes1[2] == nodes2[2] && nodes1[1] != nodes2[1] {
							equivalenceMap[nodes1[1]] = append(equivalenceMap[nodes1[1]], nodes2[1])
						}
					}

				}
			}
		}

		if instruction1.operation == "from" {
			nodes1 := instruction1.nodes
			coords1 := instruction1.coordinates
			for _, instruction2 := range instructions {
				if instruction2.operation == "from" {
					nodes2 := instruction2.nodes
					coords2 := instruction2.coordinates

					if nodes1[0] == nodes2[0] && nodes1[1] != nodes2[1] && coords1 == coords2 {
						equivalenceMap[nodes1[1]] = append(equivalenceMap[nodes1[1]], nodes2[1])
					}

					if nodes1[1] == nodes2[1] && nodes1[0] != nodes2[0] && coords1 == coords2 {
						equivalenceMap[nodes1[0]] = append(equivalenceMap[nodes1[0]], nodes2[0])
					}
				}
			}
		}
	}
	return equivalenceMap
}

func resolveEquivalences(equivalenceMap map[string][]string, knownCoordinates map[string]Coord) bool {
	newNodesFound := false
	for node := range equivalenceMap {
		if _, ok := knownCoordinates[node]; !ok {
			for _, eq := range equivalenceMap[node] {
				if _, ok := knownCoordinates[eq]; ok {
					newNodesFound = true
					knownCoordinates[node] = knownCoordinates[eq]
					break
				}
			}
		}
	}
	return newNodesFound
}

func main() {
	instructionsStrings := getInstructions("../instructions.txt")

	knownCoordinates := make(map[string]Coord)

	instructions := make([]Instruction, len(instructionsStrings))

	for i, instruction := range instructionsStrings {
		instructions[i] = parseInstruction(instruction)
	}

	equivalenceMap := findEquivalences(instructions)
	fmt.Println("Equivalent nodes:", len(equivalenceMap))
	fmt.Println("X equivalents:", equivalenceMap["X"])
	fmt.Println("WTRPVS equivalents:", equivalenceMap["WTRPVS"])

	newNodeFound := true
	runs := 0

	for newNodeFound {
		runs++
		newNodeFound = resolveEquivalences(equivalenceMap, knownCoordinates)
		for _, instruction := range instructions {
			missingNodeIdx, ok := canResolve(instruction.nodes, knownCoordinates)
			if !ok {
				continue
			}
			resolveInstruction(instruction, missingNodeIdx, knownCoordinates)
			newNodeFound = true
		}
	}

	// for _, instruction := range instructions {
	// 	knownCount := 0
	// 	var knownNodes []string

	// 	for _, node := range instruction.nodes {
	// 		if _, ok := knownCoordinates[node]; ok {
	// 			knownCount++
	// 			knownNodes = append(knownNodes, node)
	// 		}

	// 	}

	// 	if knownCount > 0 && knownCount < len(instruction.nodes) {
	// 		fmt.Println(instruction)
	// 		fmt.Println("Known nodes:", knownNodes)
	// 		fmt.Println("---")
	// 	}
	// }

	fmt.Println(knownCoordinates["X"])
	fmt.Println(len(knownCoordinates))
	fmt.Println("Iterations:", runs)
}
