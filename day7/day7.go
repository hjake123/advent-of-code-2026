package day7

import (
	"strconv"
	"strings"
	//"fmt"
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

func (c coords) Inverse() coords {
	return coords{c.x * -1, c.y * -1}
}

type instruction interface {
	get(instructions map[string][]instruction) (coords, bool)
}

type pos_instruction struct {
	pos coords
}

func (inst pos_instruction) get(_ map[string][]instruction) (coords, bool) {
	return inst.pos, true
}

func (i pos_instruction) String() string {
	return i.pos.String()
}

type rel_instruction struct {
	reference string
	offset coords
}

func (inst rel_instruction) get(instructions map[string][]instruction) (coords, bool) {
	if visited[inst.reference] {
		return coords{0,0}, false
	}

	result := query(instructions, inst.reference)
	result.x += inst.offset.x
	result.y += inst.offset.y
	return result, true
}

func (i rel_instruction) String() string {
	return i.offset.String() + " from " + i.reference
}

type between_instruction struct {
	reference_1 string
	reference_2 string
}

func (inst between_instruction) get(instructions map[string][]instruction) (coords, bool) {
	if visited[inst.reference_1] || visited[inst.reference_2] {
		return coords{0,0}, false
	}

	point_1 := query(instructions, inst.reference_1)
	point_2 := query(instructions, inst.reference_2)

	return coords{(point_2.x + point_1.x) / 2, (point_2.y + point_1.y) / 2}, true
}

func (i between_instruction) String() string {
	return "between " + i.reference_1 + " and " + i.reference_2
}

type inverse_between_instruction struct {
	center string
	other_reference string
}

func (inst inverse_between_instruction) get(instructions map[string][]instruction) (coords, bool) {
	if visited[inst.center] || visited[inst.other_reference] {
		return coords{0,0}, false
	}

	center_pos := query(instructions, inst.center)
	other_pos := query(instructions, inst.other_reference)
	displacement_x := center_pos.x - other_pos.x
	displacement_y := center_pos.y - other_pos.y
	return coords{center_pos.x + displacement_x, center_pos.y + displacement_y}, true
}

func (i inverse_between_instruction) String() string {
	return "inverse-between " + i.other_reference + " with " + i.center
}

func make_or_append_inst(instructions *map[string][]instruction, label string, inst instruction) {
	existing, exists := (*instructions)[label]
	if !exists {
		(*instructions)[label] = []instruction{}
	}
	(*instructions)[label] = append(existing, inst)

}

func parse_instructions(input string) map[string][]instruction {
	var instructions = make(map[string][]instruction)
	for line := range strings.SplitSeq(input, "\n") {
		label, inst_string, _ := strings.Cut(line, " is ")
		tokens := strings.Split(inst_string, " ")
		switch tokens[0] {
		case "at":
			// It's a positional instruction
			n1s, n2s, _ := strings.Cut(tokens[1], ",")
			n1, _ := strconv.Atoi(n1s)
			n2, _ := strconv.Atoi(n2s)
			make_or_append_inst(&instructions, label, pos_instruction{coords{n1, n2}})

		case "between":
			// It's a between instruction
			make_or_append_inst(&instructions, label, between_instruction{tokens[1], tokens[3]})
			make_or_append_inst(&instructions, tokens[1], inverse_between_instruction{label, tokens[3]})
			make_or_append_inst(&instructions, tokens[3], inverse_between_instruction{label, tokens[1]})

		default:
			// It's a relative offset instruction
			n1s, n2s, _ := strings.Cut(tokens[0], ",")
			n1, _ := strconv.Atoi(n1s)
			n2, _ := strconv.Atoi(n2s)
			make_or_append_inst(&instructions, label, rel_instruction{tokens[2], coords{n1, n2}})
			make_or_append_inst(&instructions, tokens[2], rel_instruction{label, coords{n1, n2}.Inverse()})
		}
	}
	return instructions
}

var visited = make(map[string]bool)
func query(instructions map[string][]instruction, goal string) coords {
	//fmt.Println(goal)
	instruction_set, ok := instructions[goal]
	if !ok {
		panic("Can't query " + goal + " because it has no outputting instruction")
	}
	visited[goal] = true

	for _, inst := range instruction_set {
		//fmt.Println(inst)
		result, ok := inst.get(instructions)
		if ok {
			return result
		}
	}
	return coords{0, 0}
}

func PartA(input string) string {
	visited = make(map[string]bool)
	return query(parse_instructions(input), "SHOVEL").String()
}


func PartB(input string) string {
	visited = make(map[string]bool)
	return query(parse_instructions(input), "X").String()
}
