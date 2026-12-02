package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Product struct {
	Code  string
	Count int
}

func multiplyCodes(codes []Product) int {
	p := 1
	for _, product := range codes {
		n, err := strconv.Atoi(product.Code)
		if err != nil {
			log.Fatal(err)
		}
		p *= n
	}

	return p
}

func insertProduct(codes []Product, code string, count, i int) {
	for j := len(codes) - 1; j > i; j-- {
		codes[j] = codes[j-1]
	}

	codes[i] = Product{
		Code:  code,
		Count: count,
	}

}

func main() {
	top := make([]Product, 3)
	bottom := make([]Product, 3)

	f, err := os.Open("input.csv")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	counts := make(map[string]int)

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		counts[scanner.Text()]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for code, count := range counts {
		for i := range top {
			if count > top[i].Count {
				insertProduct(top, code, count, i)

				break
			}
		}

		for i := range bottom {
			if count < bottom[i].Count || bottom[i].Count == 0 {
				insertProduct(bottom, code, count, i)

				break
			}
		}
	}

	topProduct := multiplyCodes(top)
	bottomProduct := multiplyCodes(bottom)

	fmt.Println("Product of most common IDs:", topProduct)
	fmt.Println("Product of least common IDs:", bottomProduct)
}
