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

	total2 := 0
	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid[0])-1; j++ {
			if grid[i][j] {
				total2 += checkLoop(i, j)
			}
		}
	}
	fmt.Println(total2)

}

func squareCheck(y, x int) int {
	sum := 0
	for x2 := x + 1; x2 < len(grid[0]); x2++ {
		if y+(x2-x) >= len(grid) {
			break
		}
		if grid[y][x2] && grid[y+(x2-x)][x2] && grid[y+(x2-x)][x] {
			sum++
		}
	}
	return sum
}

func squareCheckPartTwo(y, x, shift int) int {
	sum := 0
	for x2 := x + 1; x2 < len(grid[0]); x2++ {
		dist := x2 - x
		trY := y + shift
		brY := trY + dist
		blY := brY - shift
		if brY >= len(grid) || blY < 0 || x2-shift < 0 {
			break
		}
		if grid[trY][x2] && grid[brY][x2-shift] && grid[blY][x-shift] {
			sum++
			//fmt.Printf("(%d,%d),(%d,%d),(%d,%d),(%d,%d)\n", y, x, trY, x2, brY, x2-shift, blY, x-shift)
		}
	}
	return sum
}

func checkLoop(y, x int) int {
	sum := 0
	for i := range len(grid[0]) {
		if y+i <= len(grid) && x-i >= 0 {
			sum += squareCheckPartTwo(y, x, i)

		}
	}
	return sum
}
