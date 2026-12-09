package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main() {
	//testFuncs := []func(int) int{
	//	octal,
	//	bksp,
	//	rplc1With9,
	//	divideTwo,
	//	multiplyNine,
	//	apndNine,
	//}

	// Part one
	part1Funcs := []func(int) int{
		octal,
		bksp,
		apndNine,
		apndFour,
		rplc1With9,
		rplc0With3,
		multiplySeven,
		multiplySix,
		divideThree,
	}
	result := checkPossibleCombinations(part1Funcs)
	fmt.Println(result)
	sum := 0
	for _, result := range result {
		sum += result
	}
	fmt.Println(sum)

	// Part two
	const limit = 10000
	possible := make([]bool, limit)
	possible[0] = true
	queue := []int{0}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, fn := range part1Funcs {
			result := fn(current)
			if result < 0 || result >= limit {
				continue
			}
			if !possible[result] {
				possible[result] = true
				queue = append(queue, result)
			}
		}
	}

	sum2 := 0

	for i := range possible {
		if possible[i] {
			sum2 += i
		}
	}

	fmt.Println(sum2)

}

func checkPossibleCombinations(funcs []func(int) int) []int {
	// Zero button presses adds the first number
	combs := []int{0}
	// One button press
	for _, f1 := range funcs {
		result := f1(0)
		if !slices.Contains(combs, result) {
			combs = append(combs, result)
		}
		// Two button presses
		for _, f2 := range funcs {
			result := f2(f1(0))
			if !slices.Contains(combs, result) {
				combs = append(combs, result)
			}
			// Three button presses
			for _, f3 := range funcs {
				result := f3(f2(f1(0)))
				if !slices.Contains(combs, result) {
					combs = append(combs, result)
				}
			}
		}
	}
	return combs
}

func octal(number int) int {
	result, _ := strconv.Atoi(strconv.FormatInt(int64(number), 8))
	return result
}

func bksp(number int) int {
	if number < 10 {
		return 0
	}
	s := strconv.Itoa(number)
	s = s[:len(s)-1]
	newNum, _ := strconv.Atoi(s)
	return newNum
}

func rplc1With9(number int) int {
	s := []rune(strconv.Itoa(number))
	for i := range s {
		if string(s[i]) == strconv.Itoa(1) {
			s[i] = rune('0' + 9)
		}
	}
	result, _ := strconv.Atoi(string(s))
	return result
}

func rplc0With3(number int) int {
	s := []rune(strconv.Itoa(number))
	for i := range s {
		if string(s[i]) == strconv.Itoa(0) {
			s[i] = rune('0' + 3)
		}
	}
	result, _ := strconv.Atoi(string(s))
	return result
}

func apndNine(number int) int {
	if number == 0 {
		return 9
	}
	s := strconv.Itoa(number)
	newStr := s + strconv.Itoa(9)
	result, _ := strconv.Atoi(newStr)
	return result
}

func apndFour(number int) int {
	if number == 0 {
		return 4
	}
	s := strconv.Itoa(number)
	newStr := s + strconv.Itoa(4)
	result, _ := strconv.Atoi(newStr)
	return result
}

func divideTwo(number int) int   { return number / 2 }
func divideThree(number int) int { return number / 3 }

func multiplyNine(number int) int { return number * 9 }

func multiplySeven(number int) int { return number * 7 }
func multiplySix(number int) int   { return number * 6 }
