package day1

import (
	"math"
	"strconv"
	"strings"
)

func split_input_to_numbers(input string) []int {
	number_strings := strings.Split(input, "\n")
	var numbers []int
	for _, number_string := range number_strings {
		n, err := strconv.Atoi(number_string)
		if err == nil {
			numbers = append(numbers, n)
		}
	}
	return numbers
}

func solve(input string, comparator func(int, int) bool, initial_value int) int {
	freqs := make(map[int]int)

	for _, number := range split_input_to_numbers(input) {
		freqs[number]++
	}

	var top, second, third int
	top = initial_value
	second = initial_value
	third = initial_value
	for number, frequency := range freqs {
		if val, ok := freqs[top]; !ok || comparator(frequency, val){
			third = second
			second = top
			top = number
		} else if val, ok := freqs[second]; !ok ||comparator(frequency, val){
			third = second
			second = number
		} else if val, ok := freqs[third]; !ok || comparator(frequency, val){
			third = number
		}
	}

	return top * second * third
}

func greater(a int, b int) bool {
	return a > b
}

func less(a int, b int) bool {
	return a < b
}

func PartA(input string) int {
	return solve(input, greater, 0)
}

func PartB(input string) int {
	return solve(input, less, math.MaxInt)
}
