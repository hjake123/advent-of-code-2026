package day7

import "testing"

const example =
`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
Y is between Z and X
Z is at 10,0
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
Y is at 12,-10
D is between E and B`


func TestPartAExample(t *testing.T) {
	got := PartA(example)
	if got != "10185,13797" {
		t.Errorf("Expected 10185,13797; got %s", got)
	}
}

func TestPartBExample(t *testing.T) {
	got := PartB(example)
	if got != "14,-20" {
		t.Errorf("Expected 14,-20; got %s", got)
	}
}
