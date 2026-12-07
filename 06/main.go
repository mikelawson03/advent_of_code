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

type LightCoord struct {
	x int
	y int
}

type Transformation func(LightCoord, int) LightCoord

func findCorner(adjacencyMap map[string][]string) string {
	for node := range adjacencyMap {
		if len(adjacencyMap[node]) == 2 {
			return node
		}
	}
	return ""
}

func findEdgeConnection(previousNode string, adjacencyMap map[string][]string, coordinatesList map[string]LightCoord) string {
	for _, node := range adjacencyMap[previousNode] {
		if _, ok := coordinatesList[node]; !ok {
			return node
		}
	}

	return ""
}

func findInnerConnection(leftNode, topNode string, adjacencyMap map[string][]string, coordinatesList map[string]LightCoord) string {

	for _, node := range adjacencyMap[leftNode] {
		_, ok := coordinatesList[node]
		if slices.Contains(adjacencyMap[node], topNode) && !ok {
			return node
		}
	}
	return ""
}

func findDeltas(firstNode, secondNode LightCoord) (int, int) {
	x1 := firstNode.x
	y1 := firstNode.y

	x2 := secondNode.x
	y2 := secondNode.y

	xShift := x1 - x2
	yShift := y1 - y2

	return xShift, yShift
}

func checkOffset(xShift, yShift int, firstNode, secondNode LightCoord) bool {
	x := firstNode.x - xShift
	y := firstNode.y - yShift

	return x == secondNode.x && y == secondNode.y
}

func main() {
	f, err := os.Open("instructions.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	adjacencyMap := make(map[string][]string)
	grid := make(map[string][]string)
	coordinatesList := make(map[string]LightCoord)

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "-")
		node := line[0]
		connections := strings.SplitSeq(line[1], ",")
		for connection := range connections {
			adjacencyMap[node] = append(adjacencyMap[node], connection)
			adjacencyMap[connection] = append(adjacencyMap[connection], node)
		}
	}

	orientedCoords := map[string]LightCoord{
		"1": {x: 47, y: 30},
		"2": {x: 29, y: 59},
		"3": {x: 56, y: 35},
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	width := int(math.Sqrt(float64(len(adjacencyMap))))
	middle := width / 2

	corner := findCorner(adjacencyMap)
	if corner == "" {
		log.Fatal("No corners found")
	}

	grid["0"] = append(grid["0"], corner)
	grid["1"] = append(grid["1"], adjacencyMap[corner][1])
	coordinatesList[corner] = LightCoord{
		x: 0,
		y: 0,
	}
	coordinatesList[adjacencyMap[corner][1]] = LightCoord{
		x: 0,
		y: 1,
	}

	previousRow1Node := corner
	previousRow2Node := grid["1"][0]

	// populate first two rows
	for i := 1; i < width; i++ {
		row1Node := findEdgeConnection(previousRow1Node, adjacencyMap, coordinatesList)
		grid["0"] = append(grid["0"], row1Node)
		coordinatesList[row1Node] = LightCoord{
			x: i,
			y: 0,
		}

		row2Node := findInnerConnection(previousRow2Node, row1Node, adjacencyMap, coordinatesList)
		grid["1"] = append(grid["1"], row2Node)
		coordinatesList[row2Node] = LightCoord{
			x: i,
			y: 1,
		}

		if row1Node == "" {
			log.Fatal("No node found in Row 1")
		}

		if row2Node == "" {
			log.Fatal("No node found in Row 2")
		}

		previousRow1Node = row1Node
		previousRow2Node = row2Node
	}

	// populate remaining rows
	for i := 1; i < width-1; i++ {
		prevRow := strconv.Itoa(i)
		currentRow := strconv.Itoa(i + 1)
		edgeNode := findEdgeConnection(grid[prevRow][0], adjacencyMap, coordinatesList)

		grid[currentRow] = append(grid[currentRow], edgeNode)

		coordinatesList[edgeNode] = LightCoord{
			x: 0,
			y: i + 1,
		}

		prevNode := edgeNode

		for j := 1; j < width; j++ {
			nextNode := findInnerConnection(prevNode, grid[prevRow][j], adjacencyMap, coordinatesList)

			grid[currentRow] = append(grid[currentRow], nextNode)
			coordinatesList[nextNode] = LightCoord{
				x: j,
				y: i + 1,
			}

			prevNode = nextNode
		}
	}

	//calculate deltas between known, oriented coords
	xShift1To2, yShift1To2 := findDeltas(orientedCoords["1"], orientedCoords["2"])
	xShift1To3, yShift1To3 := findDeltas(orientedCoords["1"], orientedCoords["3"])

	var gridShiftX int
	var gridShiftY int

	// create transformations
	transformations := map[string]Transformation{
		"identity": func(c LightCoord, width int) LightCoord {
			return c
		},
		"flipX": func(c LightCoord, width int) LightCoord {
			return LightCoord{
				x: c.x,
				y: width - c.y - 1,
			}
		},
		"flipY": func(c LightCoord, width int) LightCoord {
			return LightCoord{
				x: width - c.x - 1,
				y: c.y,
			}
		},
		"flipXAndY": func(c LightCoord, width int) LightCoord {
			return LightCoord{
				x: width - c.x - 1,
				y: width - c.y - 1,
			}
		},
	}

	swapped := false
	transformationUsed := ""
	found := false

	targetCoords := []LightCoord{
		coordinatesList["1"],
		coordinatesList["2"],
		coordinatesList["3"],
	}

	for i := 1; i <= 2 && !found; i++ {
		for transformation := range transformations {
			var testCoords []LightCoord
			for _, coords := range targetCoords {
				if swapped {
					coords.x, coords.y = coords.y, coords.x
				}
				testCoords = append(testCoords, transformations[transformation](coords, width))
			}

			if checkOffset(xShift1To2, yShift1To2, testCoords[0], testCoords[1]) && checkOffset(xShift1To3, yShift1To3, testCoords[0], testCoords[2]) {
				transformationUsed = transformation
				found = true
				gridShiftX, gridShiftY = findDeltas(orientedCoords["1"], testCoords[0])
				break
			}
		}
		if !found {
			swapped = true
		}
	}

	if !found {
		log.Fatal("Invalid grid")
	}

	targetLight := coordinatesList["2026"]
	if swapped {
		targetLight.x, targetLight.y = targetLight.y, targetLight.x
	}
	targetLight = transformations[transformationUsed](targetLight, width)
	targetLight.x, targetLight.y = targetLight.x+gridShiftX, targetLight.y+gridShiftY

	fmt.Println("Light 2026: ", targetLight)
	fmt.Println("Middle", grid[strconv.Itoa(middle)][middle])

}
