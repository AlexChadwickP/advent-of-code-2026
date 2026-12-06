package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Light struct {
	Id         int
	Neighbours []*Light
	Distances  [4]int
}

func parseInput(file string) (map[int]*Light, error) {
	lights := make(map[int]*Light)

	getLight := func(id int) *Light {
		if lights[id] == nil {
			lights[id] = &Light{Id: id}
		}
		return lights[id]
	}

	connect := func(a, b *Light) {
		for _, neighbour := range a.Neighbours {
			if neighbour.Id == b.Id {
				return
			}
		}
		a.Neighbours = append(a.Neighbours, b)
	}

	for _, line := range strings.Split(file, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("invalid line: %q", line)
		}

		id, err := strconv.Atoi(strings.TrimSpace(left))
		if err != nil {
			return nil, err
		}
		light := getLight(id)

		for _, text := range strings.Split(right, ",") {
			neighbourId, err := strconv.Atoi(strings.TrimSpace(text))
			if err != nil {
				return nil, err
			}
			neighbour := getLight(neighbourId)

			connect(light, neighbour)
			connect(neighbour, light)
		}
	}

	return lights, nil
}

func bfs(corner *Light, cornerIndex int) {
	queue := []*Light{corner}
	visited := map[int]bool{corner.Id: true}
	corner.Distances[cornerIndex] = 0

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, neighbour := range current.Neighbours {
			if visited[neighbour.Id] {
				continue
			}

			visited[neighbour.Id] = true
			neighbour.Distances[cornerIndex] =
				current.Distances[cornerIndex] + 1

			queue = append(queue, neighbour)
		}
	}
}

func part1(input string) int {
	lights, err := parseInput(input)
	if err != nil {
		panic(err)
	}

	corners := []*Light{}
	for _, light := range lights {
		if len(light.Neighbours) == 2 {
			corners = append(corners, light)
		}
	}

	if len(corners) != 4 {
		panic("expected exactly four corners")
	}

	for index, corner := range corners {
		bfs(corner, index)
	}

	for _, light := range lights {
		d := light.Distances
		if d[0] == d[1] && d[1] == d[2] && d[2] == d[3] {
			return light.Id
		}
	}

	panic("no centre found")
}

type Point struct {
	X, Y int
}

func temporaryCoordinates(
	lights map[int]*Light,
	width int,
	leftCornerIndex int,
	rightCornerIndex int,
) map[int]Point {
	positions := make(map[int]Point)

	for id, light := range lights {
		leftDistance := light.Distances[leftCornerIndex]
		rightDistance := light.Distances[rightCornerIndex]

		x := (leftDistance - rightDistance + width - 1) / 2
		y := leftDistance - x

		positions[id] = Point{X: x, Y: y}
	}

	return positions
}

func orient(p Point, swap bool, xSign, ySign int) Point {
	if swap {
		p.X, p.Y = p.Y, p.X
	}

	return Point{
		X: p.X * xSign,
		Y: p.Y * ySign,
	}
}

func locate2026(positions map[int]Point) Point {
	required := map[int]Point{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}

	relative := func(id int) Point {
		return Point{
			X: positions[id].X - positions[1].X,
			Y: positions[id].Y - positions[1].Y,
		}
	}

	for _, swap := range []bool{false, true} {
		for _, xSign := range []int{-1, 1} {
			for _, ySign := range []int{-1, 1} {
				transform := func(id int) Point {
					p := orient(relative(id), swap, xSign, ySign)

					return Point{
						X: p.X + required[1].X,
						Y: p.Y + required[1].Y,
					}
				}

				if transform(2) == required[2] && transform(3) == required[3] {
					return transform(2026)
				}
			}
		}
	}

	panic("no orientation matches the known coordinates")
}

func part2(input string) Point {
	lights, err := parseInput(input)
	if err != nil {
		panic(err)
	}

	width := int(math.Sqrt(float64(len(lights))))

	corners := []*Light{}
	for _, light := range lights {
		if len(light.Neighbours) == 2 {
			corners = append(corners, light)
		}
	}

	if len(corners) != 4 {
		panic("expected four corners")
	}

	for index, corner := range corners {
		bfs(corner, index)
	}

	adjacentIndex := -1
	for index := 1; index < len(corners); index++ {
		if corners[index].Distances[0] == width-1 {
			adjacentIndex = index
			break
		}
	}

	if adjacentIndex == -1 {
		panic("no adjacent corner found")
	}

	positions := temporaryCoordinates(
		lights,
		width,
		0,
		adjacentIndex,
	)

	return locate2026(positions)
}
