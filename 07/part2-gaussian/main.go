package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Coord struct {
	x float64
	y float64
}

type Equation struct {
	coefficients map[string]float64
	constant     Coord
}

func (c Coord) Add(other Coord) Coord {
	return Coord{
		x: c.x + other.x,
		y: c.y + other.y,
	}
}

func (c Coord) Subtract(other Coord) Coord {
	return Coord{
		x: c.x - other.x,
		y: c.y - other.y,
	}
}

func (c Coord) Multiply(n float64) Coord {
	return Coord{
		x: c.x * n,
		y: c.y * n,
	}
}

func (c Coord) Divide(n float64) Coord {
	return Coord{
		x: c.x / n,
		y: c.y / n,
	}
}

func (e Equation) Add(other Equation) Equation {
	newCoefficients := make(map[string]float64, len(e.coefficients))
	const epsilon = 10e-10
	for c := range e.coefficients {
		val := e.coefficients[c] + other.coefficients[c]
		if math.Abs(val) > epsilon {
			newCoefficients[c] = val
		}
	}

	for c := range other.coefficients {
		if _, ok := e.coefficients[c]; !ok {
			newCoefficients[c] = other.coefficients[c]
		}
	}

	return Equation{
		coefficients: newCoefficients,
		constant:     e.constant.Add(other.constant),
	}
}

func (e Equation) Subtract(other Equation) Equation {
	return e.Add(other.Multiply(-1))
}

func (e Equation) Multiply(n float64) Equation {
	newCoefficients := make(map[string]float64, len(e.coefficients))

	for c := range e.coefficients {
		newCoefficients[c] = n * e.coefficients[c]
	}

	return Equation{
		coefficients: newCoefficients,
		constant:     e.constant.Multiply(n),
	}
}

func (e Equation) Divide(n float64) Equation {
	newCoefficients := make(map[string]float64, len(e.coefficients))

	for c := range e.coefficients {
		newCoefficients[c] = e.coefficients[c] / n
	}

	return Equation{
		coefficients: newCoefficients,
		constant:     e.constant.Divide(n),
	}
}

func (e Equation) Eliminate(other Equation, variable string) Equation {
	m := e.coefficients[variable] / other.coefficients[variable]

	scaled := other.Multiply(m)

	return e.Subtract(scaled)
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

func parseInstruction(instruction string) Equation {
	switch {
	case strings.Contains(instruction, " is at "):
		splitInstruction := strings.Split(instruction, " is at ")

		return Equation{
			coefficients: map[string]float64{
				splitInstruction[0]: 1,
			},
			constant: parseCoordinates(splitInstruction[1]),
		}
	case strings.Contains(instruction, " from "):
		splitInstruction := strings.Split(instruction, " is ")

		coefficients := make(map[string]float64)
		coefficients[splitInstruction[0]] = 1

		splitInstruction = strings.Split(splitInstruction[1], " from ")

		coords := parseCoordinates(splitInstruction[0])
		coefficients[splitInstruction[1]] = -1

		return Equation{
			coefficients: coefficients,
			constant:     coords,
		}

	case strings.Contains(instruction, " is between "):
		splitInstruction := strings.Split(instruction, " is between ")

		coefficients := make(map[string]float64)
		coefficients[splitInstruction[0]] = 2

		splitInstruction = strings.Split(splitInstruction[1], " and ")

		coefficients[splitInstruction[0]] = -1
		coefficients[splitInstruction[1]] = -1

		coords := Coord{x: 0, y: 0}

		return Equation{
			coefficients: coefficients,
			constant:     coords,
		}
	}

	return Equation{}
}

func parseCoordinates(coords string) Coord {
	coordsSlice := strings.Split(coords, ",")
	if len(coordsSlice) < 2 {
		log.Fatal("invalid coords: ", coordsSlice)
	}

	x, err := strconv.ParseFloat(coordsSlice[0], 64)
	if err != nil {
		log.Fatal(err)
	}
	y, err := strconv.ParseFloat(coordsSlice[1], 64)
	if err != nil {
		log.Fatal(err)
	}

	return Coord{
		x: x,
		y: y,
	}
}

func main() {
	instructions := getInstructions("../instructions.txt")

	equations := make([]Equation, len(instructions))
	variables := make([]string, 0)
	seenVariables := make(map[string]bool)
	knownCoordinates := make(map[string]Coord)

	// convert instructions to Equation structs and collect variables

	for i, instruction := range instructions {
		equations[i] = parseInstruction(instruction)
		for node := range equations[i].coefficients {
			if !seenVariables[node] {
				variables = append(variables, node)
				seenVariables[node] = true
			}
		}
	}

	slices.Sort(variables)

	pivotIdx := 0
	epsilon := 1e-10
	// elimination loop
	for _, v := range variables {
		for j, pivot := range equations[pivotIdx:] {
			if math.Abs(pivot.coefficients[v]) <= epsilon {
				continue
			}
			if j != pivotIdx {
				equations[pivotIdx], equations[pivotIdx+j] = equations[pivotIdx+j], equations[pivotIdx]
			}
			for k := pivotIdx + 1; k < len(equations); k++ {
				if _, ok := equations[k].coefficients[v]; ok {
					equations[k] = equations[k].Eliminate(pivot, v)
				}
			}
			pivotIdx++
			break
		}
	}

	// back substitution loop
	for i := len(equations) - 1; i >= 0; i-- {
		eq := equations[i]
		constant := eq.constant
		unknownCount := 0
		unknownVariable := ""
		var unknownCoefficient float64

		for coefficient := range eq.coefficients {
			if val, ok := knownCoordinates[coefficient]; ok {
				n := eq.coefficients[coefficient]
				constant = constant.Subtract(val.Multiply(n))
				continue
			}
			unknownCount++
			unknownVariable = coefficient
			unknownCoefficient = eq.coefficients[coefficient]
		}

		if unknownCount == 0 || unknownCount > 1 {
			continue
		}

		constant = constant.Divide(unknownCoefficient)
		knownCoordinates[unknownVariable] = constant
	}

	fmt.Println(knownCoordinates["X"])
	fmt.Println(len(variables))
	fmt.Println(len(knownCoordinates))
}
