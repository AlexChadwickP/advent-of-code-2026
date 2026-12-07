package main

import "testing"

func TestExample(t *testing.T) {
	input := `A is at 10606,13707
			B is +17,-161 from A
			C is -91,+60 from D
			E is at 10379,13888
			G is +0,-0 from H
			SHOVEL is between F and C
			F is at 9960,13817
			D is between E and B`

	got := part1(input)
	want := Point{x: 10185, y: 13797}

	if got.x != want.x || got.y != want.y {
		t.Errorf("part1(%q) = %v; want %v", input, got, want)
	}
}
