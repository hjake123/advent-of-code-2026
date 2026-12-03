package day3

import "testing"

func TestPartA1(t *testing.T) {
	got := PartA(
`#...#
.....
.....
.....
#...#`)
	if got != 1 {
		t.Errorf("Example got %d; wanted 1", got)
	}
}

func TestPartA2(t *testing.T) {
	got := PartA(
`.#..#
.....
.....
.#..#
.....`)
	if got != 1 {
		t.Errorf("Example got %d; wanted 1", got)
	}
}

func TestPartA3(t *testing.T) {
	got := PartA(
`.....
.....
.##..
.##..
.....`)
	if got != 1 {
		t.Errorf("Example got %d; wanted 1", got)
	}
}

func TestPartA4(t *testing.T) {
	got := PartA(
`#.###
.##.#
##.##
.#.#.
.##.#`)
	if got != 1 {
		t.Errorf("Example got %d; wanted 1", got)
	}
}

func TestPartA5(t *testing.T) {
	got := PartA(
`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`)
	if got != 2 {
		t.Errorf("Example got %d; wanted 2", got)
	}
}

func TestPartA6(t *testing.T) {
	got := PartA(
`#.#.#
.....
#.#.#
.....
#.#.#`)
	if got != 5 {
		t.Errorf("Example got %d; wanted 5", got)
	}
}

func TestPartA7(t *testing.T) {
	got := PartA(
`#####
#####
#####
#####
#####`)
	if got != 30 {
		t.Errorf("Example got %d; wanted 30", got)
	}
}

func TestPartB1(t *testing.T) {
	got := PartB(
`#...#
.....
.....
.....
#...#`)
	if got != 1 {
		t.Errorf("Example got %d; wanted 1", got)
	}
}

func TestPartB2(t *testing.T) {
	got := PartB(
`.#...
....#
.....
#....
...#.`)
		if got != 1 {
			t.Errorf("Example got %d; wanted 1", got)
		}
}

func TestPartB3(t *testing.T) {
	got := PartB(
`..#..
.....
#...#
.....
..#..`)
		if got != 1 {
			t.Errorf("Example got %d; wanted 1", got)
		}
}

func TestPartB4(t *testing.T) {
	got := PartB(
`....#..
.......
#......
.......
......#
.......
..#....`)
		if got != 1 {
			t.Errorf("Example got %d; wanted 1", got)
		}
}

func TestPartB5(t *testing.T) {
	got := PartB(
`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`)
	if got != 6 {
		t.Errorf("Example got %d; wanted 6", got)
	}
}

func TestPartB6(t *testing.T) {
	got := PartB(
`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`)
		if got != 6 {
			t.Errorf("Example got %d; wanted 6", got)
		}
}

// func TestPartB7(t *testing.T) {
// 	got := PartB(
// `#######
// #######
// #######
// #######
// #######
// #######
// #######`)
// 	if got != 196 {
// 		t.Errorf("Example got %d; wanted 196", got)
// 	}
// }
