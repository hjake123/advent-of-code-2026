package day12

import (
	"fmt"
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
		}
		builder.WriteRune('\n')
	}
	return builder.String()
}

type room struct {
	name rune
	recursive_schematic rune_grid
	mundane_schematic rune_grid
}

func (r room) String() string {
	var builder strings.Builder
	builder.WriteString("Name: ")
	builder.WriteRune(r.name)
	builder.WriteString("\n\n")
	builder.WriteString(r.recursive_schematic.String())
	builder.WriteRune('\n')
	builder.WriteString(r.mundane_schematic.String())
	return builder.String()
}

func parse_rooms(input string) map[rune]room {
	rooms := make(map[rune]room)

	// 0: header, 1: recursive grid, 2: mundane grid, 3: final line
	var parsing_state int

	var room_id rune
	var recursive_grid, mundane_grid rune_grid

	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			if parsing_state == 3 {
				parsing_state = 0
				rooms[room_id] = room{room_id, recursive_grid, mundane_grid}
				recursive_grid = make(rune_grid, 0)
				mundane_grid = make(rune_grid, 0)
			} else {
				parsing_state++
			}
			continue
		}
		switch parsing_state {
			case 0:
				room_id = rune(line[6])
			case 1:
				recursive_grid = append(recursive_grid, []rune(line))
			case 2:
				mundane_grid = append(mundane_grid, []rune(line))
		}
	}

	return rooms
}

type traversal struct {
	up, right, down, left bool
	length int
}

/*
 * Here's the plan.
 * The mundane shape of a room will have a path between two or more sides. Each connection between two sides is a "traversal"
 * which has a set length.
 *
 * First, we need to calculate these.
 *
 * Once we have the traversals for the mundane rooms, solving a recursive-1 room is solving a weighted graph with edges weighted per the connections
 * between the mundane rooms.
 *
 * This makes it possible to compute recursive-1 traversals for each room, by checking each of the sides of the room for the best traversal to another side. (! maybe a problem with multiple-input nodes??)
 *
 * Continue this process until we reach recursive-8, and can finally compute the left-to-right traversal
 */

func PartA(input string) int {
	rooms := parse_rooms(input)
	//fmt.Println(rooms)
	return 0
}
