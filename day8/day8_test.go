package day8

import "testing"

const example =
`Seed: abcde
Password start: 60
Password length: 8`


func TestPartAExample(t *testing.T) {
	got := PartA(example)
	if got != "dceacbed" {
		t.Errorf("Expected dceacbed; got %s", got)
	}
}
