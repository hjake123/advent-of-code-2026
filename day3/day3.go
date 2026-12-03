package day3

import "strings"

const tree = '#'

// Count the number of "grid aligned squares" in the input character grid.
func PartA(input string) int {
	var squares int
	lines := strings.Split(input, "\n")
	for ul_y, line := range lines {
		for ul_x, char := range line {
			if char == tree {
				// We've identified a tree. Treating it as the upper left corner of a square,
				// can we find an upper-right and lower-left corner?
				for ur_x := ul_x + 1; ur_x < len(line); ur_x++ {
					if line[ur_x] == tree {
						// We've found an upper-right tree!
						distance := ur_x - ul_x
						bl_y := ul_y + distance
						if bl_y < len(lines) && lines[bl_y][ul_x] == tree && lines[bl_y][ur_x] == tree{
							// We found bottom corners too!
							// This is a square!
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}

func safe_index_grid(grid []string, x int, y int) byte {
	if y >= len(grid) || x >= len(grid[0]) || y < 0 || x < 0 {
		return '?'
	}
	return grid[y][x]
}

// Count the number of "rotated" (???) squares in the input character grid.
func PartB(input string) int {
	var squares int
	grid := strings.Split(input, "\n")

	for T1_y, T1_line := range grid {
		for T1_x, T1_candidate := range T1_line {
			if T1_candidate == tree {
				// T1 has been identified.
				// Scan for T2
				for T2_y := T1_y; T2_y < len(grid); T2_y++ {
					for T2_x := T1_x + 1; T2_x < len(grid[T2_y]); T2_x++ {
						if grid[T2_y][T2_x] == tree {
							// T2 has been identified.
							displacement_x := T2_x - T1_x
							displacement_y := T2_y - T1_y

							// T3 should be at T2 + (displacement_y, -displacement_x)
							T3 := safe_index_grid(grid, T2_x + displacement_y, T2_y - displacement_x)

							// T4 should be at T1 + (displacement_y, -displacement_x)
							T4 := safe_index_grid(grid, T1_x + displacement_y, T1_y - displacement_x)

							if T3 == tree && T4 == tree {
								squares++
							}
						}
					}
				}

			}
		}
	}

	return squares
}

/*
 * Finding rotated squares:
 *
 * For every tree (T1):
 * Scan the segment of the grid to the right and level with or below that tree for another tree (T2).
 * If one is found, note the X and Y displacement T1 -> T2.
 * Check for a tree T2 -> T3 with displacement Y, -X
 * Check for a tree T1 -> T4 with displacement Y, -X
 * If we find T3 and T4, that's a square.
 *
 * ...dear God I hope it is, at least...
*/
