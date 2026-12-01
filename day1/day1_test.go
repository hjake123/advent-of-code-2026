package day1

import (
	"testing"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPartAExample(t *testing.T) {
	got := PartA(example)
	if got != "186276" {
		t.Errorf("Example got %s; wanted 186276", got)
	}
}

func TestPartBExample(t *testing.T) {
	got := PartB(example)
	if got != "193050" {
		t.Errorf("Example got %s; wanted 193050", got)
	}
}
