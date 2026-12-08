package main

import (
	"aoc2026/internal/util"
	"fmt"
)

func main() {
	sum := 0
	for line := range util.ReadLines("day04/input.txt") {
		sum += checkBarcode(line)
	}
	fmt.Println(sum)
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
