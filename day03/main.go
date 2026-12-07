package main

import (
	"aoc2026/internal/util"
	"fmt"
	"slices"
)

var grid [][]bool

func main() {
	lines := slices.Collect(util.ReadLines("day03/input.txt"))

	grid = make([][]bool, len(lines))
	for i := range grid {
		grid[i] = make([]bool, len(lines[0]))
	}
	for i, line := range lines {
		for j, r := range line {
			grid[i][j] = r == '#'
		}
	}
	total := 0
	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid[0])-1; j++ {
			if grid[i][j] {
				total += squareCheck(i, j)
			}
		}
	}
	fmt.Println(total)
}

func squareCheck(a, b int) int {
	sum := 0
	for i := b + 1; i < len(grid[0]); i++ {
		if grid[a][i] {
			if a+(i-b) < len(grid) && grid[a+(i-b)][i] {
				if grid[a+(i-b)][b] {
					sum++
				}
			}
		}
	}
	return sum
}
