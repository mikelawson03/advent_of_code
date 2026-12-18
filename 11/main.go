package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type conditional struct {
	operator string
	n        int
}

type equation struct {
	operation string
	val       int
}

type Range struct {
	min int
	max int
}

type Instruction struct {
	condition conditional
	eq        equation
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
		line := scanner.Text()

		if line != "" {
			instructions = append(instructions, line)
		}
	}

	if scanner.Err() != nil {
		log.Fatal(err)
	}

	return instructions
}

func parseInstructions(instructions []string) []Instruction {
	var parsed []Instruction
	for _, line := range instructions {
		var inst Instruction
		if strings.Contains(line, " if ") {
			splitLine := strings.Split(line, " if ")
			var condition = ""
			line, condition = splitLine[0], splitLine[1]
			var cond conditional
			n := 0
			switch {
			case strings.Contains(condition, " < "):
				splitLine = strings.Split(condition, " < ")
				cond.operator = "<"
			case strings.Contains(condition, " > "):
				splitLine = strings.Split(condition, " > ")
				cond.operator = ">"
			}

			n, err := strconv.Atoi(splitLine[1])
			if err != nil {
				log.Fatal(err)
			}

			cond.n = n
			inst.condition = cond

		}

		op := ""
		val := 0
		var err error
		var splitLine []string
		switch {
		case strings.Contains(line, " + "):
			op = "+"
			splitLine = strings.Split(line, " + ")

		case strings.Contains(line, " - "):
			op = "-"
			splitLine = strings.Split(line, " - ")
			splitLine = strings.Split(splitLine[0], " = ")
		}

		val, err = strconv.Atoi(splitLine[1])
		if err != nil {
			log.Fatal(err)
		}

		eq := equation{
			operation: op,
			val:       val,
		}

		inst.eq = eq
		parsed = append(parsed, inst)
	}
	return parsed
}

// returns false if acc fails condition, returns true if acc passes condition or no condition present
func checkCondition(acc int, cond conditional) bool {
	switch cond.operator {
	case ">":
		if acc <= cond.n {
			return false
		}
		return true
	case "<":
		if acc >= cond.n {
			return false
		}
		return true
	default:
		return true
	}
}

func executeOperation(acc int, eq equation) int {
	if eq.operation == "-" {
		return eq.val - acc
	}
	return acc + eq.val
}

func executeReverseOp(acc int, eq equation) int {
	if eq.operation == "-" {
		return eq.val - acc
	}
	return acc - eq.val
}

func checkBreakpointMinMax(inst Instruction) string {
	if (inst.eq.operation == "+" && inst.condition.operator == "<") ||
		(inst.eq.operation == "-" && inst.condition.operator == ">") {
		return "max"
	}

	return "min"
}

func evaluateTransformedBranch(breakpoint int, r Range, inst Instruction) (Range, bool) {
	var newRange Range
	newMin := 0
	newMax := 0
	valid := false

	switch checkBreakpointMinMax(inst) {

	case "max":
		newMin = r.min
		newMax = min(r.max, breakpoint-1)
	case "min":
		newMin = max(r.min, breakpoint+1)
		newMax = r.max
	}

	if newMin <= newMax {
		valid = true
		executedMin := executeReverseOp(newMin, inst.eq)
		executedMax := executeReverseOp(newMax, inst.eq)

		newRange.min = min(executedMin, executedMax)
		newRange.max = max(executedMin, executedMax)

	}

	return newRange, valid
}

func evaluateSkippedBranch(inst Instruction, r Range) (Range, bool) {
	var newRange Range
	newMin := 0
	newMax := 0
	valid := false

	switch inst.condition.operator {
	case ">":
		newMin = r.min
		newMax = min(r.max, inst.condition.n)
	case "<":
		newMin = max(r.min, inst.condition.n)
		newMax = r.max
	}

	if newMin <= newMax {
		valid = true

		newRange.min = newMin
		newRange.max = newMax
	}

	return newRange, valid
}

func main() {
	start := time.Now()
	instructions := getInstructions("instructions.txt")

	acc := 2026

	parsed := parseInstructions(instructions)
	for _, inst := range parsed {
		if checkCondition(acc, inst.condition) {
			acc = executeOperation(acc, inst.eq)
		}
	}

	ranges := []Range{
		{min: 2026, max: 2026},
	}
	// counter := 0

	for _, inst := range slices.Backward(parsed) {
		newRanges := []Range{}
		breakpoint := 0

		if inst.condition.operator == "" {
			for _, r := range ranges {
				processedMin := executeReverseOp(r.min, inst.eq)
				processedMax := executeReverseOp(r.max, inst.eq)

				newRanges = append(newRanges, Range{
					min: min(processedMin, processedMax),
					max: max(processedMin, processedMax),
				})
			}
		}

		if inst.condition.operator != "" {
			breakpoint = executeOperation(inst.condition.n, inst.eq)
			for _, r := range ranges {
				transformed, valid := evaluateTransformedBranch(breakpoint, r, inst)
				if valid {
					newRanges = append(newRanges, transformed)
				}

				skipped, valid := evaluateSkippedBranch(inst, r)
				if valid {
					newRanges = append(newRanges, skipped)
				}

			}

		}

		for {
			var mergedRanges []Range
			merged := make([]bool, len(newRanges))
			for i, a := range newRanges {
				if merged[i] {
					continue
				}
				for j, b := range newRanges[i+1:] {
					if merged[i+j+1] {
						continue
					}
					if a.max >= b.min-1 && a.min <= b.max+1 {
						merged[i], merged[i+j+1] = true, true
						mergedRanges = append(mergedRanges, Range{
							min: min(a.min, b.min),
							max: max(a.max, b.max),
						})
						break
					}
				}
				if !merged[i] {
					mergedRanges = append(mergedRanges, newRanges[i])
				}
			}
			if len(mergedRanges) == len(newRanges) {
				break
			}
			newRanges = mergedRanges

		}

		ranges = newRanges
	}
	total := 0
	for _, r := range ranges {
		total += r.max - r.min + 1
	}
	fmt.Println("Location ID:", acc)
	fmt.Println("Number of location IDs:", total)
	fmt.Println("Number of ranges:", len(ranges))
	fmt.Printf("Elapsed: %v\n", time.Since(start))

}
