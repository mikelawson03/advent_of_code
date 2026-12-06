package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func mult(button string, total int) (int, error) {
	val, err := strconv.Atoi(button[1:])
	if err != nil {
		return 0, err
	}

	return total * val, nil
}

func div(button string, total int) (int, error) {
	val, err := strconv.Atoi(button[1:])
	if err != nil {
		return 0, err
	}

	return total / val, nil
}

func swap(button string, total int) (int, error) {
	valFrom := button[0]
	valTo := button[3]

	totalStr := strconv.Itoa(total)

	var swappedStr strings.Builder

	for _, char := range totalStr {
		if char == rune(valFrom) {
			swappedStr.WriteByte(valTo)
			continue
		}
		swappedStr.WriteByte(byte(char))
	}

	result, err := strconv.Atoi(swappedStr.String())
	if err != nil {
		return 0, err
	}

	return result, nil
}

func convertOctal(total int) (int, error) {
	res, err := strconv.Atoi(strconv.FormatInt(int64(total), 8))
	if err != nil {
		return 0, err
	}

	return res, nil
}

func backspace(total int) (int, error) {
	strTotal := strconv.Itoa(total)
	if len(strTotal) == 1 {
		return 0, nil
	}
	strTotal = strTotal[0 : len(strTotal)-1]
	res, err := strconv.Atoi(strTotal)
	if err != nil {
		return 0, err
	}

	return res, nil
}

func getButtonResult(button string, total int) (int, error) {
	if button[0] == '*' {
		return mult(button, total)
	}

	if button[0] == '/' {
		return div(button, total)
	}

	if len(button) > 1 && button[1:3] == "->" {
		return swap(button, total)
	}

	if button == "oct" {
		return convertOctal(total)
	}

	if button == "bksp" {
		return backspace(total)
	}

	if total == 0 {
		val, err := strconv.Atoi(button)
		if err != nil {
			return 0, err
		}
		return val, nil
	}

	strResult := strconv.Itoa(total) + button
	result, err := strconv.Atoi(strResult)
	if err != nil {
		return 0, err
	}
	return result, nil

}

func traverseButtons(buttons []string, loopTotal int, foundNumbers map[int]int) {
	for _, button := range buttons {
		newTotal, err := getButtonResult(button, loopTotal)
		if err != nil {
			log.Fatal(err)
		}
		_, ok := foundNumbers[newTotal]
		if ok || newTotal > 9999 {
			continue
		}
		foundNumbers[newTotal]++
		traverseButtons(buttons, newTotal, foundNumbers)
	}
}

func main() {
	data, err := os.ReadFile("buttons.txt")
	if err != nil {
		log.Fatal(err)
	}

	buttonString := string(data)
	buttonString = strings.ReplaceAll(string(data), "[", "")
	buttonString = strings.TrimSpace(strings.ReplaceAll(string(buttonString), "]", ""))
	buttons := strings.Split(buttonString, " ")

	numbersFoundThreeButton := make(map[int]int)
	numbersFoundAllButtons := make(map[int]int)
	total := 0
	totalAllButtons := 0

	for _, button1 := range buttons {
		loopTotal := 0

		loopTotal, err := getButtonResult(button1, loopTotal)
		if err != nil {
			log.Fatal(err)
		}
		_, ok := numbersFoundThreeButton[loopTotal]
		if !ok {
			total += loopTotal
			numbersFoundThreeButton[loopTotal]++
		}

		for _, button2 := range buttons {
			loopTotal, err := getButtonResult(button2, loopTotal)
			if err != nil {
				log.Fatal(err)
			}
			_, ok := numbersFoundThreeButton[loopTotal]
			if !ok {
				total += loopTotal
				numbersFoundThreeButton[loopTotal]++
			}

			for _, button3 := range buttons {
				loopTotal, err := getButtonResult(button3, loopTotal)
				if err != nil {
					log.Fatal(err)
				}
				_, ok := numbersFoundThreeButton[loopTotal]
				if !ok {
					total += loopTotal
					numbersFoundThreeButton[loopTotal]++
				}
			}
		}

	}

	traverseButtons(buttons, totalAllButtons, numbersFoundAllButtons)
	for n := range numbersFoundAllButtons {
		totalAllButtons += n
	}

	fmt.Println("Three buttons:", total)
	fmt.Println("All buttons:", totalAllButtons)
}
