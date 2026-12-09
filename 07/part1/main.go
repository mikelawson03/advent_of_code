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
	operation    string
	coordinates  Coord
	dependencies []string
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

func parseInstruction(instruction string) Instruction {
	switch {
	case strings.HasPrefix(instruction, "at "):
		op := "at"

		coords := parseCoordinates(strings.TrimPrefix(instruction, "at "))

		return Instruction{
			operation:   op,
			coordinates: coords,
		}
	case strings.Contains(instruction, " from "):
		dependencies := make([]string, 1)
		op := "from"

		splitInstruction := strings.Split(instruction, " from ")
		if len(splitInstruction) < 2 {
			log.Fatal("invalid instruction:", instruction)
		}

		coords := parseCoordinates(splitInstruction[0])
		dependencies[0] = splitInstruction[1]

		return Instruction{
			operation:    op,
			coordinates:  coords,
			dependencies: dependencies,
		}
	case strings.HasPrefix(instruction, "between "):
		op := "between"
		dependencies := strings.Split(strings.TrimPrefix(instruction, "between "), " and ")
		if len(dependencies) < 2 {
			log.Fatal("invalid instruction:", instruction)
		}

		return Instruction{
			operation:    op,
			dependencies: dependencies,
		}

	default:
		return Instruction{}
	}
}

func find(node string, instructions map[string]string, knownCoordinates map[string]Coord) Coord {
	if coords, ok := knownCoordinates[node]; ok {
		return coords
	}

	instruction := parseInstruction(instructions[node])

	switch instruction.operation {
	case "at":
		coords := instruction.coordinates
		knownCoordinates[node] = coords
		return coords
	case "between":

		for _, dep := range instruction.dependencies {
			find(dep, instructions, knownCoordinates)
		}

		first := knownCoordinates[instruction.dependencies[0]]
		second := knownCoordinates[instruction.dependencies[1]]

		coords := Coord{
			x: (first.x + second.x) / 2,
			y: (first.y + second.y) / 2,
		}

		knownCoordinates[node] = coords
		return coords

	case "from":
		find(instruction.dependencies[0], instructions, knownCoordinates)
		point := knownCoordinates[instruction.dependencies[0]]

		x := point.x + instruction.coordinates.x
		y := point.y + instruction.coordinates.y

		coords := Coord{
			x: x,
			y: y,
		}

		knownCoordinates[node] = coords
		return coords

	default:
		return Coord{}
	}
}

func main() {
	f, err := os.Open("../instructions.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	instructions := make(map[string]string)
	knownCoordinates := make(map[string]Coord)

	for scanner.Scan() {
		node, instruction, found := strings.Cut(scanner.Text(), " is ")
		if !found {
			log.Fatal("Invalid instruction: ", scanner.Text())
		}

		instructions[node] = instruction
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	coords := find("SHOVEL", instructions, knownCoordinates)

	fmt.Println(coords)

}
