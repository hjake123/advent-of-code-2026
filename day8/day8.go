package day8

import (
	"strconv"
	"strings"
)

func naive_solve(seed string, password_start int, password_len int) string {
	target_length := password_start + password_len

	password := seed
	var iteration int

	for len(password) < target_length {
		iteration++
		builder := strings.Builder{}
		for i := iteration * 2 - 2; i >= iteration - 1; i-- {
			builder.WriteByte(password[i])
		}
		password = password + builder.String()
	}

	pass_password_word := password[(password_start-1):(password_start+password_len-1)]
	return pass_password_word
}

func PartA(input string) string {
	lines := strings.Split(input, "\n")
	seed := strings.Split(lines[0], " ")[1]
	password_start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	password_len, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])
	return naive_solve(seed, password_start, password_len)
}

func clever_solve(seed string, password_start int, password_len int) string {
	return "???"
}

func PartB(input string) string {
	lines := strings.Split(input, "\n")
	seed := strings.Split(lines[0], " ")[1]
	password_start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	password_len, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])


	return clever_solve(seed, password_start + 100000000000000, password_len)
}
