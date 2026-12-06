package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	input, err := os.ReadFile("inputs/day06.txt")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1: ", part1(string(input)))

	part2Ans := part2(string(input))
	fmt.Printf("Part 2: %d,%d\n", part2Ans.X, part2Ans.Y)
}
