package day11

import (
	"strconv"
	"strings"
)

func interpret(line string, acc int) (int, bool) {
	tokens := strings.Split(line, " ")
	conditional := len(tokens) > 5

	if conditional {
		less_than := tokens[7] == "<"
		condition_value, _ := strconv.Atoi(tokens[8])
		if less_than && acc >= condition_value || !less_than && acc <= condition_value {
			return 0, false
		}
	}

	subtract := tokens[3] == "-"
	if subtract {
		value, _ := strconv.Atoi(tokens[2])
		return value - acc, true
	} else {
		value, _ := strconv.Atoi(tokens[4])
		return acc + value, true
	}
}

func PartA(program string) int {
	acc := 2026
	for _, line := range strings.Split(program, "\n") {
		result, should_apply := interpret(line, acc)
		if should_apply {
			acc = result
		}
	}
	return acc
}
