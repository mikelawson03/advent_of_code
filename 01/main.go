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

func main() {
	var top [3]Product

	f, err := os.Open("input.csv")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	d := make(map[string]int)

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		d[scanner.Text()]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for code, count := range d {
		for i := range top {
			if count > top[i].Count {
				for j := len(top) - 1; j > i; j-- {
					top[j] = top[j-1]
				}

				top[i] = Product{
					Code:  code,
					Count: count,
				}

				break
			}
		}
	}

	p := 1
	for _, product := range top {
		n, err := strconv.Atoi(product.Code)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(n)
		p = p * n
	}

	fmt.Println(p)
}
