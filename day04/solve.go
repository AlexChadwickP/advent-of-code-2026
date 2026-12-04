package main

import "strings"

func part1(input string) int {
	total := 0
	for _, line := range parseInput(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		total += fewestInstructions(line)
	}
	return total
}

func part2(input string) int {
	return fewestInstructions(strings.Join(parseInput(input), ""))
}

func parseInput(input string) []string {
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return nil
	}

	lines := strings.Split(input, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

func fewestInstructions(barcode string) int {
	colors := []rune(barcode)

lengths:
	for length := 1; length <= len(colors); length++ {
		instructions := make([]rune, length) // 0 means "not set yet"

		for position, color := range colors {
			if color == '?' {
				continue
			}

			slot := position % length

			switch existing := instructions[slot]; {
			case existing == 0:
				instructions[slot] = color
			case existing != color:
				continue lengths
			}
		}

		return length
	}

	return 0
}
