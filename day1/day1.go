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

func PartA(input string) string {
	freqs := make(map[int]int)

	for _, number := range split_input_to_numbers(input) {
		freqs[number]++
	}

	var top, second, third int
	for number, frequency := range freqs {
		if val, ok := freqs[top]; !ok || frequency > val{
			third = second
			second = top
			top = number
		} else if val, ok := freqs[second]; !ok || frequency > val{
			third = second
			second = number
		} else if val, ok := freqs[third]; !ok || frequency > val{
			third = number
		}
	}

	return strconv.Itoa(top * second * third)
}

func PartB(input string) string {
	freqs := make(map[int]int)

	for _, number := range split_input_to_numbers(input) {
		freqs[number]++
	}

	var bottom, second, third int
	bottom = math.MaxInt
	second = math.MaxInt
	third = math.MaxInt
	for number, frequency := range freqs {
		if val, ok := freqs[bottom]; !ok || frequency < val{
			third = second
			second = bottom
			bottom = number
		} else if val, ok := freqs[second]; !ok || frequency < val{
			third = second
			second = number
		} else if val, ok := freqs[third]; !ok || frequency < val{
			third = number
		}
	}

	return strconv.Itoa(bottom * second * third)
}
