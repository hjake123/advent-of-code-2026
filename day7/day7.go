package day7

import (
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

type instruction interface {
	get(instructions map[string]instruction) coords
	inputs() []string
}

type pos_instruction struct {
	pos coords
}

func (inst pos_instruction) get(_ map[string]instruction) coords {
	return inst.pos
}

func (inst pos_instruction) inputs() []string {
	return make([]string, 0)
}

func (i pos_instruction) String() string {
	return i.pos.String()
}

type rel_instruction struct {
	reference string
	offset coords
}

func (inst rel_instruction) get(instructions map[string]instruction) coords {
	result := instructions[inst.reference].get(instructions)
	result.x += inst.offset.x
	result.y += inst.offset.y
	return result
}

func (inst rel_instruction) inputs() []string {
	var inputs = make([]string, 0)
	inputs = append(inputs, inst.reference)
	return inputs
}

func (i rel_instruction) String() string {
	return i.offset.String() + " from " + i.reference
}

type between_instruction struct {
	reference_1 string
	reference_2 string
}

func (inst between_instruction) get(instructions map[string]instruction) coords {
	point_1 := instructions[inst.reference_1].get(instructions)
	point_2 := instructions[inst.reference_2].get(instructions)

	return coords{(point_2.x + point_1.x) / 2, (point_2.y + point_1.y) / 2}
}

func (inst between_instruction) inputs() []string {
	var inputs = make([]string, 0)
	inputs = append(inputs, inst.reference_1)
	inputs = append(inputs, inst.reference_2)
	return inputs
}

func (i between_instruction) String() string {
	return "between " + i.reference_1 + " and " + i.reference_2
}

func parse_instructions(input string) map[string]instruction {
	var instructions = make(map[string]instruction)
	for line := range strings.SplitSeq(input, "\n") {
		label, inst_string, _ := strings.Cut(line, " is ")
		tokens := strings.Split(inst_string, " ")
		switch tokens[0] {
		case "at":
			// It's a positional instruction
			n1s, n2s, _ := strings.Cut(tokens[1], ",")
			n1, _ := strconv.Atoi(n1s)
			n2, _ := strconv.Atoi(n2s)


			instructions[label] = pos_instruction{coords{n1, n2}}

		case "between":
			// It's a between instruction
			instructions[label] = between_instruction{tokens[1], tokens[3]}

		default:
			// It's a relative offset instruction
			n1s, n2s, _ := strings.Cut(tokens[0], ",")
			n1, _ := strconv.Atoi(n1s)
			n2, _ := strconv.Atoi(n2s)
			instructions[label] = rel_instruction{tokens[2], coords{n1, n2}}
		}
	}
	return instructions
}

func PartA(input string) string {
	instructions := parse_instructions(input)
	return instructions["SHOVEL"].get(instructions).String()
}

func query(instructions map[string]instruction, params map[string]string, target string) coords {
	inst, ok := instructions[target]
	if ok {
		return inst.get(instructions)
	}

	// Find the thing output by the instruction that takes target as an input
	output, ok := params[target]
	if ok {
		instruction_yielding_target := instructions[output]

		_, is_pos_inst := instruction_yielding_target.(pos_instruction)
		if is_pos_inst {
			panic("This cannot be! If it was a pos instruction, how did it take target as an input?")
		}

		rel_inst, is_rel_inst := instruction_yielding_target.(rel_instruction)
		if is_rel_inst {
			output_coords := query(instructions, params, output)
			return output_coords.OffsetBy(rel_inst.offset)
		}

		between_inst, is_between_inst := instruction_yielding_target.(between_instruction)
		if is_between_inst {
			output_coords := query(instructions, params, output)
			var other_param_coords coords
			if between_inst.reference_1 != target {
				other_param_coords = query(instructions, params, between_inst.reference_1)
			} else if between_inst.reference_2 != target {
				other_param_coords = query(instructions, params, between_inst.reference_2)
			}
			return coords{2 * output_coords.x - other_param_coords.x, 2 * output_coords.y - other_param_coords.y}
		}
		panic("No valid instruction...?")
	}
	panic("No way to get the target " + target)
}

func PartB(input string) string {
	// instructions := parse_instructions(input)
	// var params_to_instructions = make(map[string]string)
 //
	// for id, inst := range instructions {
	// 	fmt.Println(id, inst)
	// 	for _, param := range inst.inputs() {
	// 		params_to_instructions[param] = id
	// 	}
	// }
	// //fmt.Println(instructions)
 //
	// return query(instructions, params_to_instructions, "TBN").String()
	return "unimplemented"
}
