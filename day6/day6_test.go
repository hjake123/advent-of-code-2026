package day6

import "testing"

const example =
`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestPartA(t *testing.T) {
	got := PartA(example)
	if got != 6 {
		t.Errorf("Got %d, expected 6", got)
	}
}

func TestPartBExample(t *testing.T) {
	got := PartBExample(example)
	if got != "12,22" {
		t.Errorf("Got %s; expected 12,22", got)
	}
}
