package main

import (
	"fmt"
	"os"
	"hyperlynx/aoc2026/day1"
)

func load(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Print(err)
	}
	return string(b)
}


func main() {
	fmt.Println("Welcome, AOC 2026!")
	day1_input := load("puzzle_inputs/day1")
	fmt.Println("Day 1a:", day1.PartA(day1_input))
	fmt.Println("Day 1b:", day1.PartB(day1_input))
}
