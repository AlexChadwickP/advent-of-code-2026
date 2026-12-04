package main

import "strings"

func part1(input string) uint64 {
	return distanceTravelled(strings.TrimSpace(input))
}

func part2(input string) uint64 {
	return distanceTravelled(rearrangeProgram(strings.TrimSpace(input)))
}

func distanceTravelled(program string) uint64 {
	const waypoints = "roygbv"
	pos := 0 // sitting on 'r'; incrementing before each check stands in for skip(1)
	var distance uint64

	for i := 0; i < len(program); i++ {
		target := program[i]
		for {
			pos = (pos + 1) % len(waypoints)
			distance++
			if waypoints[pos] == target {
				break
			}
		}
	}

	return distance
}

func rearrangeProgram(program string) string {
	const order = "rvbgyo"
	var counts [len(order)]int

	for i := 0; i < len(program); i++ {
		idx := strings.IndexByte(order, program[i])
		if idx == -1 {
			panic("invalid color")
		}
		counts[idx]++
	}

	var b strings.Builder
	b.Grow(len(program))
	for i, count := range counts {
		b.WriteString(strings.Repeat(string(order[i]), count))
	}
	return b.String()
}
