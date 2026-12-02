package day2

import "strings"

var spectrum = map[rune]int{'r':0, 'o':1, 'y':2, 'g':3, 'b':4, 'v':5}

func distance(color rune, next_color rune) int {
	raw_distance := spectrum[next_color] - spectrum[color]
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
	var letters = make(map[rune]int)
	for _, letter := range input {
		letters[letter]++
	}

	var rearranged strings.Builder
	reversed_spectrum := "rvbgyo"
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
