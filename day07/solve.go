package main

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

func isBetween(a, b Point) Point {
	x := (a.x + b.x) / 2
	y := (a.y + b.y) / 2

	return Point{x, y}
}

func isAt(p Point) Point {
	return Point{p.x, p.y}
}

func isAtDelta(p Point, s Point) Point {
	return Point{s.x + p.x, s.y + p.y}
}

type Location struct {
	id        string
	kind      string
	pair      Point
	coord     *Point
	dependsOn []*Location
}

type Instruction struct {
	ID   string
	Kind string
	Pair Point // coordinates for "at"; delta for "from"
	Deps []string
}

func parsePoint(s string) (Point, error) {
	vals := strings.Split(s, ",")
	if len(vals) != 2 {
		return Point{}, errors.New("invalid input")
	}

	x, err := strconv.Atoi(vals[0])
	if err != nil {
		return Point{}, errors.New("invalid input for x")
	}

	y, err := strconv.Atoi(vals[1])
	if err != nil {
		return Point{}, errors.New("invalid input for y")
	}

	return Point{x, y}, nil
}

func parseInstruction(line string) (Instruction, error) {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return Instruction{}, errors.New("invalid instruction")
	}

	instruction := Instruction{ID: fields[0]}

	switch {
	case len(fields) == 4 && fields[2] == "at":
		instruction.Kind = "at"
		pair, err := parsePoint(fields[3])
		if err != nil {
			return Instruction{}, err
		}
		instruction.Pair = pair
	case len(fields) == 5 && fields[3] == "from":
		instruction.Kind = "from"
		pair, err := parsePoint(fields[2])
		if err != nil {
			return Instruction{}, err
		}
		instruction.Pair = pair
		instruction.Deps = []string{fields[4]}
	case len(fields) == 6 && fields[2] == "between":
		instruction.Kind = "between"
		instruction.Deps = []string{fields[3], fields[5]}
	default:
		return Instruction{}, fmt.Errorf("invalid instruction %q", line)
	}

	return instruction, nil
}

func parseInput(input string) []Instruction {
	lines := strings.Split(input, "\n")
	instructions := make([]Instruction, 0, len(lines))

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		val, err := parseInstruction(line)
		if err != nil {
			panic(fmt.Errorf("line %d (%q): %w", i+1, line, err))
		}
		instructions = append(instructions, val)
	}

	return instructions
}

func buildGraph(instructions []Instruction) map[string]*Location {
	locations := make(map[string]*Location)

	getOrCreate := func(id string) *Location {
		if location, exists := locations[id]; exists {
			return location
		}

		location := &Location{id: id}
		locations[id] = location
		return location
	}

	for _, instruction := range instructions {
		location := getOrCreate(instruction.ID)
		location.kind = instruction.Kind
		location.pair = instruction.Pair

		if instruction.Kind == "at" {
			point := instruction.Pair
			location.coord = &point
		}

		for _, dependencyID := range instruction.Deps {
			dependency := getOrCreate(dependencyID)
			location.dependsOn = append(location.dependsOn, dependency)
		}
	}

	return locations
}

func resolveGraph(location *Location) (Point, error) {
	if location == nil {
		return Point{}, errors.New("missing location")
	}

	if location.coord != nil {
		return *location.coord, nil
	}

	if location.kind == "" {
		return Point{}, fmt.Errorf("undefined location %s", location.id)
	}

	for _, dependency := range location.dependsOn {
		if _, err := resolveGraph(dependency); err != nil {
			return Point{}, err
		}
	}

	var result Point

	switch location.kind {
	case "from":
		result = isAtDelta(location.pair, *location.dependsOn[0].coord)

	case "between":
		result = isBetween(
			*location.dependsOn[0].coord,
			*location.dependsOn[1].coord,
		)

	default:
		return Point{}, fmt.Errorf("unknown instruction for %s", location.id)
	}

	location.coord = &result
	return result, nil
}

func part1(input string) Point {
	instructions := parseInput(input)
	locations := buildGraph(instructions)
	point, err := resolveGraph(locations["SHOVEL"])
	if err != nil {
		panic(err)
	}

	return point
}

type equation map[int]*big.Rat

func addCoefficient(row equation, column int, value *big.Rat) {
	sum := new(big.Rat).Set(value)
	if old := row[column]; old != nil {
		sum.Add(sum, old)
	}
	if sum.Sign() == 0 {
		delete(row, column)
	} else {
		row[column] = sum
	}
}

func subtractEquation(row, other equation, factor *big.Rat) {
	for column, value := range other {
		term := new(big.Rat).Mul(factor, value)
		addCoefficient(row, column, term.Neg(term))
	}
}

func solveCoordinates(instructions []Instruction, target string) (Point, error) {
	ids := make(map[string]int)
	register := func(id string) {
		if _, exists := ids[id]; !exists {
			ids[id] = len(ids)
		}
	}
	for _, instruction := range instructions {
		register(instruction.ID)
		for _, dependency := range instruction.Deps {
			register(dependency)
		}
	}
	targetColumn, exists := ids[target]
	if !exists {
		return Point{}, fmt.Errorf("unknown location %s", target)
	}
	n := len(ids)
	basis := make(map[int]equation)
	for _, instruction := range instructions {
		row := make(equation)
		add := func(column, value int) {
			addCoefficient(row, column, big.NewRat(int64(value), 1))
		}
		a := ids[instruction.ID]
		switch instruction.Kind {
		case "at":
			add(a, 1)
			add(n, instruction.Pair.x)
			add(n+1, instruction.Pair.y)
		case "from":
			add(a, 1)
			add(ids[instruction.Deps[0]], -1)
			add(n, instruction.Pair.x)
			add(n+1, instruction.Pair.y)
		case "between":
			add(a, 2)
			add(ids[instruction.Deps[0]], -1)
			add(ids[instruction.Deps[1]], -1)
		default:
			return Point{}, fmt.Errorf("unknown instruction kind %q", instruction.Kind)
		}

		for {
			pivot := n
			for column := range row {
				if column < pivot {
					pivot = column
				}
			}
			if pivot == n {
				if row[n] != nil || row[n+1] != nil {
					return Point{}, fmt.Errorf("inconsistent instructions near %s", instruction.ID)
				}
				break
			}
			factor := new(big.Rat).Set(row[pivot])
			if previous, exists := basis[pivot]; exists {
				subtractEquation(row, previous, factor)
				continue
			}
			for _, value := range row {
				value.Quo(value, factor)
			}
			basis[pivot] = row
			break
		}
	}

	row := equation{targetColumn: big.NewRat(1, 1)}
	for column := 0; column < n; column++ {
		coefficient := row[column]
		if coefficient == nil {
			continue
		}
		pivot, exists := basis[column]
		if !exists {
			return Point{}, fmt.Errorf("coordinates of %s are not uniquely determined", target)
		}
		subtractEquation(row, pivot, new(big.Rat).Set(coefficient))
	}
	coordinates := [2]int{}
	for axis := 0; axis < 2; axis++ {
		value := new(big.Rat)
		if row[n+axis] != nil {
			value.Neg(row[n+axis])
		}
		if !value.IsInt() || !value.Num().IsInt64() {
			return Point{}, fmt.Errorf("coordinate of %s is not a representable integer: %s", target, value)
		}
		integer := value.Num().Int64()
		coordinates[axis] = int(integer)
		if int64(coordinates[axis]) != integer {
			return Point{}, fmt.Errorf("coordinate of %s overflows int", target)
		}
	}
	return Point{coordinates[0], coordinates[1]}, nil
}

// Replace your existing part2 with this version (it returns Point, not int).
func part2(input string) Point {
	point, err := solveCoordinates(parseInput(input), "X")
	if err != nil {
		panic(err)
	}
	return point
}
