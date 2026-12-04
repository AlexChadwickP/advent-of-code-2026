package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	input, err := os.ReadFile("inputs/day01.txt")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1: ", part1(string(input)))
	fmt.Println("Part 2: ", part2(string(input)))
}
