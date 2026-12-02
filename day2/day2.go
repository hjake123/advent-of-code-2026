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
	for range letters['r'] {
		rearranged.WriteRune('r')
	}
	for range letters['v'] {
		rearranged.WriteRune('v')
	}
	for range letters['b'] {
		rearranged.WriteRune('b')
	}
	for range letters['g'] {
		rearranged.WriteRune('g')
	}
	for range letters['y'] {
		rearranged.WriteRune('y')
	}
	for range letters['o'] {
		rearranged.WriteRune('o')
	}

	return rearranged.String()
}

func PartB(input string) int {
	return RobotDistance(rearrange(input))
}
