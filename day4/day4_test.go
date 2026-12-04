package day4

import "testing"

const example =
`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

func TestValidateTrivial(t *testing.T) {
	got := validate("rgb", "rgb")
	if got != true {
		t.Errorf("Got %t, expected true", got)
	}
}

func TestValidateInvalid(t *testing.T) {
	got := validate("ovo", "rgb")
	if got != false {
		t.Errorf("Got %t, expected false", got)
	}
}


func TestValidate(t *testing.T) {
	got := validate("rgb", "rgbrgbrbgr")
	if got != true {
		t.Errorf("Got %t, expected true", got)
	}
}

func TestMinInstructions1(t *testing.T) {
	got := min_instructions("rgbrgbrgbr")
	if got != 3 {
		t.Errorf("Got %d, expected 3", got)
	}
}

func TestMinInstructions2(t *testing.T) {
	got := min_instructions("?vo")
	if got != 2 {
		t.Errorf("Got %d, expected 2", got)
	}
}

func TestMinInstructions3(t *testing.T) {
	got := min_instructions("o??v???y")
	if got != 5 {
		t.Errorf("Got %d, expected 5", got)
	}
}

func TestMinInstructions4(t *testing.T) {
	got := min_instructions("??bg?v??")
	if got != 4 {
		t.Errorf("Got %d, expected 4", got)
	}
}

func TestMinInstructions5(t *testing.T) {
	got := min_instructions("??b?????")
	if got != 1 {
		t.Errorf("Got %d, expected 1", got)
	}
}

func TestMinInstructions6(t *testing.T) {
	got := min_instructions("???")
	if got != 1 {
		t.Errorf("Got %d, expected 1", got)
	}
}

func TestPartAExample(t *testing.T) {
	got := PartA(example)
	if got != 16 {
		t.Errorf("Got %d, expected 16", got)
	}
}

func TestPartB(t *testing.T) {
	const example_b =
`rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`
	got := PartB(example_b)
	if got != 16 {
		t.Errorf("Got %d, expected 16", got)
	}
}
