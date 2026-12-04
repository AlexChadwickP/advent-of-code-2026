package main

import (
	"sort"
	"strconv"
	"strings"
)

type Entry struct {
	key   int
	count int
}

func part1(input string) int {
	keys := getOrderedKeys(input)

	return keys[0] * keys[1] * keys[2]
}

func part2(input string) int {
	keys := getOrderedKeys(input)
	n := len(keys)

	return keys[n-1] * keys[n-2] * keys[n-3]
}

func getOrderedKeys(input string) []int {
	m := make(map[int]int)

	split := strings.Split(input, "\n")

	for line := range split {
		num, err := strconv.Atoi(split[line])
		if err != nil {
			panic(err)
		}

		m[num]++
	}

	entries := make([]Entry, 0, len(m))
	for key, count := range m {
		entries = append(entries, Entry{key, count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count > entries[j].count
	})

	keys := make([]int, len(entries))

	for i, e := range entries {
		keys[i] = e.key
	}

	return keys
}
