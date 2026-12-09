package day9

import (
	"strings"
	//"fmt"
)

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

func parse_grid(input string) rune_grid {
	var grid rune_grid
	for line := range strings.SplitSeq(input, "\n") {
		var row = make([]rune, 0)
		for _, r := range line {
			row = append(row, r)
		}
		grid = append(grid, row)
	}
	return grid
}

var trace_print_times = map[rune]int{'|':2, '-':3, 'F':5, '7':7, 'L':11, 'J':13}

// Calculates the time to print the traces PRESENT on the board
func print_time_calc(board rune_grid) int {
	var time int
	for y, row := range board {
		for x, trace := range row {
			from_left := x - 1
			if from_left < 0 {
				from_left = 0
			}
			from_top := y - 1
			if from_top < 0 {
				from_top = 0
			}
			time += trace_print_times[trace] * (1 + x * 1000 + y)
		}
	}
	return time
}

type connections struct {
	left bool
	right bool
	up bool
	down bool
}

var connections_schema = map[rune]connections{
	'|':connections{false, false, true, true},
	'-':connections{true, true, false, false},
	'F':connections{false, true, false, true},
	'7':connections{true, false, false, true},
	'L':connections{false, true, true, false},
	'J':connections{true, false, true, false},
	'.':connections{true, true, true, true},
	'#':connections{false, false, false, false}}

func deduce_trace(board *rune_grid, x int, y int) rune {
	left := x != 0 && connections_schema[(*board)[y][x-1]].right
	up := y != 0 && connections_schema[(*board)[y-1][x]].down
	right := x+1 < len(*board) && connections_schema[(*board)[y][x+1]].left
	down := y+1 < len(*board) && connections_schema[(*board)[y+1][x]].up

	left_sure := left && (*board)[y][x-1] != '.'
	up_sure := up && (*board)[y-1][x] != '.'
	right_sure := right && (*board)[y][x+1] != '.'
	down_sure := down && (*board)[y+1][x] != '.'

	//fmt.Println(x, y, up, left, down, right)

	if left_sure && up_sure || left && up && !right && !down {
		return 'J'
	}
	if left_sure && down_sure || left && !up && !right && down {
		return '7'
	}
	if up_sure && right_sure || !left && up && right && !down {
		return 'L'
	}
	if right_sure && down_sure || !left && !up && right && down {
		return 'F'
	}
	if left_sure && right_sure || left && right && !up && !down {
		return '-'
	}
	if up_sure && down_sure || up && down && !right && !left {
		return '|'
	}

	return '.'
}

func deduce_repair(board *rune_grid) {
	repaired_traces := 1

	for repaired_traces > 0 {
		repaired_traces = 0
		for y, row := range *board {
			for x, trace := range row {
				if trace == '.' {
					(*board)[y][x] = deduce_trace(board, x, y)
					if (*board)[y][x] != '.' {
						repaired_traces++
					}
				}
			}
		}
		//fmt.Println(*board)
	}

}

func PartA(input string) int {
	board := parse_grid(input)
	//fmt.Println(board)

	deduce_repair(&board)
	// fmt.Println(board)

	return print_time_calc(board)
}
