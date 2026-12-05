package day5

import (
	"strconv"
	"strings"
	"slices"
)

type Button interface {
	Press(string) string
}

type AppendButton struct {
	A string
}

func (b AppendButton) Press(screen string) string {
	if screen == "0" {
		return b.A
	}
	return screen + b.A
}

func (b AppendButton) String() string {
	return "append:" + b.A
}

type MultiplyButton struct {
	A int
}

func (b MultiplyButton) Press(screen string) string {
	screen_value, _ := strconv.Atoi(screen)
	return strconv.Itoa(screen_value * b.A)
}

func (b MultiplyButton) String() string {
	return "multiply:" + strconv.Itoa(b.A)
}

type DivideButton struct {
	A int
}

func (b DivideButton) Press(screen string) string {
	screen_value, _ := strconv.Atoi(screen)
	return strconv.Itoa(screen_value / b.A)
}

func (b DivideButton) String() string {
	return "divide:" + strconv.Itoa(b.A)
}

type ReplaceButton struct {
	A string
	B string
}

func (b ReplaceButton) Press(screen string) string {
	return strings.ReplaceAll(screen, b.A, b.B)
}

func (b ReplaceButton) String() string {
	return "replace:" + b.A + "->" + b.B
}

type OctalButton struct {}

func (b OctalButton) Press(screen string) string {
	screen_value, _ := strconv.Atoi(screen)
	return strconv.FormatInt(int64(screen_value), 8)
}

func (b OctalButton) String() string {
	return "octal"
}

type BackspaceButton struct {}

func (b BackspaceButton) Press(screen string) string {
	if len(screen) == 1 {
		return "0"
	}
	return screen[0:len(screen) - 1]
}

func (b BackspaceButton) String() string {
	return "backspace"
}

func parse_button(button_string string) Button {
	bs, _ := strings.CutPrefix(button_string, "[")
	bs, _ = strings.CutSuffix(bs, "]")
	bs, is_mult := strings.CutPrefix(bs, "*")
	if is_mult {
		i, _ := strconv.Atoi(bs)
		return MultiplyButton{i}
	}
	bs, is_div := strings.CutPrefix(bs, "/")
	if is_div {
		i, _ := strconv.Atoi(bs)
		return DivideButton{i}
	}
	bs, is_oct := strings.CutPrefix(bs, "oct")
	if is_oct {
		return OctalButton{}
	}
	bs, is_bksp := strings.CutPrefix(bs, "bksp")
	if is_bksp {
		return BackspaceButton{}
	}
	a, b, is_assign := strings.Cut(bs, "->")
	if is_assign {
		return ReplaceButton{a, b}
	}
	return AppendButton{bs}
}

func parse_buttons(buttons_string string) []Button {
	var buttons []Button
	for button_string := range strings.SplitSeq(buttons_string, " ") {
		buttons = append(buttons, parse_button(button_string))
	}
	return buttons
}

func button_presser(buttons []Button, number_so_far string, depth uint) []int {
	var numbers []int

	for _, button := range buttons {
		modified_number := button.Press(number_so_far)
		n, _ := strconv.Atoi(modified_number)
		numbers = append(numbers, n)

		if depth < 2 {
			numbers = slices.AppendSeq(numbers, slices.Values(button_presser(buttons, modified_number, depth + 1)))
		}

	}
	return numbers
}

func super_button_presser(buttons []Button, number_so_far string) []int {
	var numbers []int
	for _, button := range buttons {
		modified_number := button.Press(number_so_far)
		if len(modified_number) > 4 {
			// We're too long! Abort!
			continue
		}
		n, _ := strconv.Atoi(modified_number)
		numbers = append(numbers, n)
		numbers = slices.AppendSeq(numbers, slices.Values(super_button_presser(buttons, modified_number)))
	}
	return numbers
}

// For a list of Microwave Buttons, return the sum of every DISTINCT number that can be found by
// pressing three of the buttons (using recursive backtracking).
func PartA(buttons_string string) int {
	buttons := parse_buttons(buttons_string)
	numbers := make(map[int]bool)

	for _, number := range button_presser(buttons, "0", 0) {
		numbers[number] = true
	}

	var sum int
	var check []int
	for number := range numbers {
		check = append(check, number)
		sum += number
	}
	return sum
}

func PartB(buttons_string string) int {
	buttons := parse_buttons(buttons_string)
	numbers := make(map[int]bool)

	for _, number := range super_button_presser(buttons, "0") {
		numbers[number] = true
	}

	var sum int
	var check []int
	for number := range numbers {
		check = append(check, number)
		sum += number
	}
	return sum
}

