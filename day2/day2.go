package day2

import "strings"

const spectrum = "roygbv"
const reversed_spectrum = "rvbgyo"

func distance(color rune, next_color rune) int {
	raw_distance := strings.IndexRune(spectrum, next_color) - strings.IndexRune(spectrum, color)
	if raw_distance < 1 {
		return raw_distance + 6
	}
	return raw_distance
}

func RobotDistance(program string) int {
	var total int
	current_color := 'r'

	for _, next_color := range program {
		total += distance(current_color, next_color)
		current_color = next_color
	}
	return total
}

func rearrange(input string) string {
	letters := make(map[rune]int)
	for _, letter := range input {
		letters[letter]++
	}

	var rearranged strings.Builder
	for _, letter := range reversed_spectrum {
		for range letters[letter] {
			rearranged.WriteRune(letter)
		}
	}

	return rearranged.String()
}

func PartB(input string) int {
	return RobotDistance(rearrange(input))
}
