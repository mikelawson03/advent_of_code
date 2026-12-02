package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func countStops(route string) map[rune]int {
	counts := make(map[rune]int)

	for _, val := range route {
		counts[val]++
	}

	return counts
}

func getStepDistance(current, next, pathLength int) int {
	stepDistance := next - current
	if stepDistance <= 0 {
		stepDistance += pathLength
	}
	return stepDistance
}

func getRouteDistance(route, path string) int {
	currentIdx := 0
	distance := 0
	for _, val := range route {
		nextIdx := strings.IndexRune(path, val)
		if nextIdx == -1 {
			log.Fatalf("Invalid waypoint: %c", val)
		}

		stepDistance := getStepDistance(currentIdx, nextIdx, len(path))

		distance += stepDistance
		currentIdx = nextIdx

	}

	return distance
}

func getLongestDistance(counts map[rune]int, longestPath, path string) int {
	current := 0
	longestDistance := 0
	for _, char := range longestPath {
		count := counts[char]
		if count == 0 {
			continue
		}
		next := strings.IndexRune(path, char)
		stepDistance := getStepDistance(current, next, len(path))
		longestDistance += stepDistance + (count-1)*len(path)
		current = next
	}

	return longestDistance
}

func getLongestPath(path string) string {
	var longestPath strings.Builder

	longestPath.WriteByte(path[0])

	for i := len(path) - 1; i > 0; i-- {
		longestPath.WriteByte(path[i])
	}

	return longestPath.String()
}

func main() {
	path := "roygbv"
	longestPath := getLongestPath(path)
	data, err := os.ReadFile("route.txt")
	if err != nil {
		log.Fatal(err)
	}
	providedRoute := strings.TrimSpace(string(data))
	distance := getRouteDistance(providedRoute, path)

	fmt.Println("Total distance:", distance)

	counts := countStops(providedRoute)
	longestDistance := getLongestDistance(counts, longestPath, path)

	fmt.Println("Longest distance:", longestDistance)

}
