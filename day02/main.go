package main

import (
	"aoc2026/internal/util"
	"cmp"
	"fmt"
	"slices"
)

func main() {
	input := util.ReadAll("day02/input.txt")

	//test1 := "obbvb"
	//test2 := "roygbv"
	//test3 := "vbgyor"
	//test4 := "vvvvvv"
	//test := "rybryb"
	//test := "vrvbvg"
	//test := "groovyyoyo"
	//test := "roygbvroygbvroygbv"

	sum := partOne(input)
	fmt.Println(sum)

	fmt.Println(partTwo(input))

}

func partTwo(input string) int {
	//fmt.Println(string(sortString(input)))
	return partOne(string(sortString(input)))

}

func sortString(s string) []rune {
	runes := []rune(s)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(valuesPartTwo[b], valuesPartTwo[a])
	})
	return runes
}

func partOne(input string) int {

	sum := 0
	prev := 1
	for _, c := range input {
		v := values[c]
		if v > prev {
			sum += v - prev
		} else if v < prev {
			sum += 6 - (prev - v)
		} else {
			sum += 6
		}
		prev = v
	}
	return sum
}

var values = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

var valuesPartTwo = map[rune]int{
	'r': 7,
	'o': 2,
	'y': 3,

	'g': 4,
	'b': 5,
	'v': 6,
}
