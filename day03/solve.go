package main

import "strings"

type cellType int

const (
	ground cellType = iota
	tree
)

type square struct {
	row, col, size int
}

type point struct {
	x, y int
}

func part1(input string) int {
	return len(findSquares(constructGrid(input)))
}

func part2(input string) int {
	return countRotatedSquares(constructGrid(input))
}

func constructGrid(input string) [][]cellType {
	input = strings.TrimRight(input, "\r\n")
	if input == "" {
		return nil
	}

	lines := strings.Split(input, "\n")
	grid := make([][]cellType, len(lines))

	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		row := make([]cellType, len(line))
		for j := 0; j < len(line); j++ {
			if line[j] == '#' {
				row[j] = tree
			} // anything else stays ground, the zero value
		}
		grid[i] = row
	}

	return grid
}

func findSquares(grid [][]cellType) []square {
	var squares []square

	if len(grid) == 0 {
		return squares
	}

	height := len(grid)
	width := len(grid[0])

	for _, row := range grid {
		if len(row) != width {
			panic("grid must be rectangular")
		}
	}

	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			maxSize := min(height-row, width-col)

			for size := 2; size <= maxSize; size++ {
				bottom := row + size - 1
				right := col + size - 1

				isSquare := grid[row][col] == tree &&
					grid[row][right] == tree &&
					grid[bottom][col] == tree &&
					grid[bottom][right] == tree

				if isSquare {
					squares = append(squares, square{row, col, size})
				}
			}
		}
	}

	return squares
}

func countRotatedSquares(grid [][]cellType) int {
	trees := make(map[point]struct{})
	for row, cells := range grid {
		for col, cell := range cells {
			if cell == tree {
				trees[point{col, row}] = struct{}{}
			}
		}
	}

	count := 0

	for a := range trees {
		for b := range trees {
			if a == b {
				continue
			}

			dx := b.x - a.x
			dy := b.y - a.y

			// Offset both endpoints by the rotated side vector.
			c := point{b.x - dy, b.y + dx}
			d := point{a.x - dy, a.y + dx}

			_, hasC := trees[c]
			_, hasD := trees[d]
			if hasC && hasD {
				count++
			}
		}
	}

	return count / 4
}
