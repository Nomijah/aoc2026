package main

import (
	"aoc2026/internal/util"
	"fmt"
	"sort"
	"strconv"
)

func main() {
	entriesMap := make(map[string]int)

	for line := range util.ReadLines("day01/input.txt") {
		entriesMap[line]++
	}

	type Pair struct {
		key string
		val int
	}

	items := make([]Pair, 0, len(entriesMap))

	for k, v := range entriesMap {
		items = append(items, Pair{k, v})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].val > items[j].val
	})

	fmt.Println(convertToInt(items[0].key) * convertToInt(items[1].key) * convertToInt(items[2].key))

	sort.Slice(items, func(i, j int) bool {
		return items[i].val < items[j].val
	})

	fmt.Println(convertToInt(items[0].key) * convertToInt(items[1].key) * convertToInt(items[2].key))

}

func convertToInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
