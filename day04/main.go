package main

import (
	"aoc2026/internal/util"
	"fmt"
	"strings"
)

func main() {
	sum := 0
	for line := range util.ReadLines("day04/input.txt") {
		sum += checkBarcode(line)
	}
	fmt.Println(sum)

	part2 := strings.Join(strings.Fields(util.ReadAll("day04/input.txt")), "")
	//fmt.Println(part2)
	fmt.Println(checkBarcode(part2))
}

func checkBarcode(s string) int {
	for p := 1; ; p++ {
		if fits(s, p) {
			return p
		}
	}
}

func fits(s string, p int) bool {
	slots := make([]rune, p)
	for i, r := range s {
		if s[i] == '?' {
			continue
		}

		slot := i % p

		if slots[slot] == 0 {
			slots[slot] = r
		} else if slots[slot] != r {
			return false
		}
	}
	return true
}
