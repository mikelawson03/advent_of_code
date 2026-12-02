package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func getLongestRoute(longestPath, route string) string {
	counts := make(map[rune]int)

	for _, val := range route {
		counts[val]++
	}

	var longestRoute strings.Builder
	for _, point := range longestPath {
		for range counts[point] {
			longestRoute.WriteString(string(point))
		}
	}

	return longestRoute.String()
}

func getRouteDistance(route, path string) int {
	currentIdx := 0
	distance := 0
	for _, val := range route {
		nextIdx := strings.IndexRune(path, val)
		if nextIdx == -1 {
			log.Fatalf("Invalid waypoint: %c", val)
		}

		stepDistance := nextIdx - currentIdx

		if stepDistance <= 0 {
			stepDistance += len(path)
		}

		distance += stepDistance
		currentIdx = nextIdx

	}

	return distance
}

func main() {
	path := "roygbv"
	longestPath := "rvbgyo"
	data, err := os.ReadFile("route.txt")
	if err != nil {
		log.Fatal(err)
	}
	providedRoute := strings.TrimSpace(string(data))

	distance := getRouteDistance(providedRoute, path)

	fmt.Println("Total distance:", distance)

	longestRoute := getLongestRoute(longestPath, providedRoute)
	longestDistance := getRouteDistance(longestRoute, path)
	fmt.Println("Longest distance:", longestDistance)

}
