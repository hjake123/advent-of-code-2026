package day9

import "testing"

func TestPartA1(t *testing.T) {
	got := PartA(
`F-7
|#|
L-J`)
	if got != 50104 {
		t.Errorf("Expected 50104, got %d", got)
	}
}

func TestPartA2(t *testing.T) {
	got := PartA(
`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`)
	if got != 1853455 {
		t.Errorf("Expected 1853455, got %d", got)
	}
}

func TestPartA3(t *testing.T) {
	got := PartA(
`F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`)
	if got != 290521 {
		t.Errorf("Expected 290521, got %d", got)
	}
}

func TestPartA4(t *testing.T) {
	got := PartA(
`...#..
......
F...F.
L..7..
......
...#..`)
	if got != 290521 {
		t.Errorf("Expected 290521, got %d", got)
	}
}

