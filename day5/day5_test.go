package day5

import "testing"

const example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestPartAExample(t *testing.T) {
	got := PartA(example)
	if got != 4268 {
		t.Errorf("Got %d, expected 4268", got)
	}
}

func TestPartBExample(t *testing.T) {
	got := PartB(example)
	if got != 35332647 {
		t.Errorf("Got %d, expected 35332647", got)
	}
}
