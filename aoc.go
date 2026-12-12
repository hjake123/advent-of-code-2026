package main

import (
	"fmt"
	"hyperlynx/aoc2026/day1"
	"hyperlynx/aoc2026/day2"
	"hyperlynx/aoc2026/day3"
	"hyperlynx/aoc2026/day4"
	"hyperlynx/aoc2026/day5"
	"hyperlynx/aoc2026/day6"
	"hyperlynx/aoc2026/day7"
	"hyperlynx/aoc2026/day8"
	"hyperlynx/aoc2026/day9"
	"hyperlynx/aoc2026/day10"
	"hyperlynx/aoc2026/day11"
	"hyperlynx/aoc2026/day12"
	"os"
	"strings"
)

func load(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Print(err)
	}
	return strings.TrimSpace(string(b))
}


func main() {
	fmt.Println("Welcome, AOC 2026!")
	day1_input := load("puzzle_inputs/day1")
	fmt.Println("Day 1a:", day1.PartA(day1_input))
	fmt.Println("Day 1b:", day1.PartB(day1_input))
	day2_input := load("puzzle_inputs/day2")
	fmt.Println("Day 2a:", day2.RobotDistance(day2_input))
	fmt.Println("Day 2b:", day2.PartB(day2_input))
	day3_input := load("puzzle_inputs/day3")
	fmt.Println("Day 3a:", day3.PartA(day3_input))
	fmt.Println("Day 3b:", day3.PartB(day3_input))
	day4_input := load("puzzle_inputs/day4")
	fmt.Println("Day 4a:", day4.PartA(day4_input))
	fmt.Println("Day 4b:", day4.PartB(day4_input))
	day5_input := load("puzzle_inputs/day5")
	fmt.Println("Day 5a:", day5.PartA(day5_input))
	fmt.Println("Day 5b:", day5.PartB(day5_input))
	day6_input := load("puzzle_inputs/day6")
	fmt.Println("Day 6a:", day6.PartA(day6_input))
	fmt.Println("Day 6b:", day6.PartB(day6_input))
	day7_input := load("puzzle_inputs/day7")
	fmt.Println("Day 7a:", day7.PartA(day7_input))
	//fmt.Println("Day 7b: ???"/*, day7.PartB(day7_input)*/)
	day8_input := load("puzzle_inputs/day8")
	fmt.Println("Day 8a:", day8.PartA(day8_input))
	//fmt.Println("Day 8b:", day8.PartB(day8_input))
	day9_input := load("puzzle_inputs/day9")
	fmt.Println("Day 9a:", day9.PartA(day9_input))
	day10_input := load("puzzle_inputs/day10")
	fmt.Println("Day 10a:", day10.PartA(day10_input))
	day11_input := load("puzzle_inputs/day11")
	fmt.Println("Day 11a:", day11.PartA(day11_input))
	// day12_input := load("puzzle_inputs/day12")
	// fmt.Println("Day 12a:", day12.PartA(day12_input))
}
