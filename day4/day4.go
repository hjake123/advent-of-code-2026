package day4

import (
	"strings"
	"slices"
)

func validate(barcode string, candidate string) bool {
	if barcode == candidate {
		return true
	}

	var candidate_index int
	var wildcard_assignments = make(map[int]byte)

	for _, bar_char := range []byte(barcode) {
		if bar_char != candidate[candidate_index] && bar_char != '?' {
			if candidate[candidate_index] == '?' {
				// If this wildcard is already assigned to a different barcode char, we need to reject.validate
				assignment, ok := wildcard_assignments[candidate_index]
				if ok {
					if assignment != bar_char {
						return false
					}
				} else {
					// This wildcard isn't assigned yet. Do that.
					wildcard_assignments[candidate_index] = bar_char
				}

			} else {
				return false
			}
		}
		candidate_index++
		candidate_index %= len(candidate)
	}
	return true
}

func min_instructions(barcode string) int {
	min_barcode := barcode
	for i := len(barcode) - 1; i > 0; i-- {
		candidate := barcode[0:i]
		if validate(barcode, candidate) {
			min_barcode = candidate
		}
	}
	return len(min_barcode)
}

func PartA(input string) int {
	var result int
	for line := range strings.SplitSeq(input, "\n") {
		min := min_instructions(line)
		result += min
	}
	return result
}

func PartB(input string) int {
	return min_instructions(strings.Join(slices.Collect(strings.SplitSeq(input, "\n")), ""))
}
