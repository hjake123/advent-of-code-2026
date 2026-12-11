package day10

import (
	"math"
	"strconv"
	"strings"
)

type coords struct {
	x, y int
}

func (c coords) String() string {
	return strconv.Itoa(c.x) + "," + strconv.Itoa(c.y)
}

func (c coords) OffsetBy(o coords) coords {
	return coords{c.x + o.x, c.y + o.y}
}

type rune_grid [][]rune

func (g rune_grid) String() string {
	var builder strings.Builder
	for _, row := range g {
		for _, cell := range row {
			builder.WriteRune(cell)
			//builder.WriteRune(' ')
		}
		builder.WriteRune('\n')
	}
	return builder.String()
}

func parse_grids(input string) []rune_grid {
	var grids []rune_grid = make([]rune_grid, 0)
	var grid = make(rune_grid, 0)
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			grids = append(grids, grid)
			grid = make(rune_grid, 0)
		}
		var row = make([]rune, 0)
		for _, r := range line {
			row = append(row, r)
		}
		grid = append(grid, row)
	}
	grids = append(grids, grid)
	return grids
}
const wall = '#'
const robot = '@'
const shelter = 'S'

func solve_grid(grid rune_grid) int {
	var sum int
	for y, row := range grid {
		for x, cell := range row {
			if cell == '@' {
				robot_coords := coords{x, y}
				sum += bfs_count(grid, robot_coords, 0, make(map[coords]bool))
			}
		}
	}

	return sum
}

var offsets = []coords{coords{0, -1}, coords{0, 1}, coords{-1, 0}, coords{1, 0}}

func bfs_count(grid rune_grid, robot_coords coords, depth int, visited map[coords]bool) int {
	if grid[robot_coords.y][robot_coords.x] == 'S' {
		return depth
	}
	if grid[robot_coords.y][robot_coords.x] == '#' {
		return math.MaxInt
	}
	min_distance_to_goal := math.MaxInt
	visited[robot_coords] = true
	for _, offset := range offsets {
		adjacent_coords := robot_coords.OffsetBy(offset)
		if !visited[adjacent_coords] {
			goal_distance := bfs_count(grid, adjacent_coords, depth + 1, visited)
			if goal_distance < min_distance_to_goal {
				min_distance_to_goal = goal_distance
			}
		}
	}

	return min_distance_to_goal
}

func PartA(input string) int {
	running_total := 1
	for _, grid := range parse_grids(input) {
		running_total *= solve_grid(grid)
	}
	return running_total
}

// func solve_grid_b(grid rune_grid) int {
// 	var robots []coords
// 	for y, row := range grid {
// 		for x, cell := range row {
// 			if cell == '@' {
// 				robot_coords := coords{x, y}
// 				robots = append(robots, robot_coords)
// 			}
// 		}
// 	}
//
// 	return bfs_count_b(grid, robots, 0, make(map[coords]bool))
// }
//
// func bfs_count_b(grid rune_grid, robots []coords, depth int, visited map[coords]bool) int {
// 	all_robots_safe := true
// 	for _, robot := range robots {
// 		if grid[robot.y][robot.x] != 'S' {
// 			all_robots_safe = false
// 		}
// 	}
// 	if all_robots_safe {
// 		return depth
// 	}
//
// 	min_distance_to_goal := math.MaxInt
// 	visited[robot] = true
// 	for _, offset := range offsets {
// 		adjacent_coords := robot_coords.OffsetBy(offset)
// 		if !visited[adjacent_coords] {
// 			goal_distance := bfs_count(grid, adjacent_coords, depth + 1, visited)
// 			if goal_distance < min_distance_to_goal {
// 				min_distance_to_goal = goal_distance
// 			}
// 		}
// 	}
//
// 	return min_distance_to_goal
// }
//
// func PartB(input string) int {
// 	running_total := 1
// 	for _, grid := range parse_grids(input) {
// 		running_total *= solve_grid_b(grid)
// 	}
// 	return running_total
// }
