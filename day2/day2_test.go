package day2

import "testing"

func TestPartAExample(t *testing.T) {
	a := RobotDistance("obbvb")
	if a != 16 {
		t.Errorf("Example got %d; wanted 16", a)
	}
	b := RobotDistance("roygbv")
	if b != 11 {
		t.Errorf("Example got %d; wanted 11", b)
	}
	c := RobotDistance("vbgyor")
	if c != 30 {
		t.Errorf("Example got %d; wanted 30", c)
	}
	d := RobotDistance("vvvvvv")
	if d != 35 {
		t.Errorf("Example got %d; wanted 35", d)
	}
}

func TestRearrangement(t *testing.T) {
	a := rearrange("rybryb")
	if a != "rrbbyy" {
		t.Errorf("Example got %s; wanted rrbbyy", a)
	}
	b := rearrange("vrvbvg")
	if b != "rvvvbg" {
		t.Errorf("Example got %s; wanted rvvvbg", b)
	}
}

func TestPartBExample(t *testing.T) {
	a := PartB("rybryb")
	if a != 32 {
		t.Errorf("Example got %d; wanted 32", a)
	}
	b := PartB("vrvbvg")
	if b != 33 {
		t.Errorf("Example got %d; wanted 33", b)
	}
	c := PartB("groovyyoyo")
	if c != 55 {
		t.Errorf("Example got %d; wanted 55", c)
	}
	d := PartB("roygbvroygbvroygbv")
	if d != 103 {
		t.Errorf("Example got %d; wanted 103", d)
	}
}
