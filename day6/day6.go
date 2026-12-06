package day6

import (
	//"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func parse_lights(input string) map[int][]int {
	var lights = make(map[int][]int)

	for line := range strings.SplitSeq(input, "\n") {
		id_string, links_string, _ := strings.Cut(line, "-")
		id, _ := strconv.Atoi(id_string)
		var links []int
		for link_string := range strings.SplitSeq(links_string, ",") {
			link, _ := strconv.Atoi(link_string)
			links = append(links, link)

			linked_light, exists := lights[link]
			if !exists {
				var initial []int
				lights[link] = initial
			}
			lights[link] = append(linked_light, id)
		}

		_, exists := lights[id]
		if !exists {
			var initial []int
			lights[id] = initial
		}
		lights[id] = slices.AppendSeq(lights[id], slices.Values(links))
	}

	return lights
}

func PartA(input string) int {
	lights := parse_lights(input)

	var centrality = make(map[int]int)
	for light, links := range lights {
		if len(links) < 4 {
			centrality[light] = 0
		}
	}

	search_depth := 1
	for len(centrality) < len(lights) {
		for light, links := range lights {
			_, already_set := centrality[light]
			if already_set {
				continue
			}

			for _, link := range links {
				link_centrality, centrality_set := centrality[link]
				if centrality_set && link_centrality == (search_depth - 1){
					centrality[light] = search_depth
				}
			}
		}
		search_depth++
	}


	var center, max_centrality int
	for light, score := range centrality {
		if score > max_centrality {
			max_centrality = score
			center = light
		}
	}

	return center
}

type coords struct {
	x, y int
}

func (c coords) String() string {
	return strconv.Itoa(c.x) + "," + strconv.Itoa(c.y)
}

func (c coords) Swap() coords {
	return coords{c.y, c.x}
}

func build_grid(graph map[int][]int) [][]int {
	var grid [][]int
	var line, previous_line []int
	var visited = make(map[int]bool)

	var first_corner int
	for id, links := range graph {
		if len(links) == 2 {
			first_corner = id
			break
		}
	}
	line = append(line, first_corner)
	visited[first_corner] = true
	cursor := graph[first_corner][0]
	cursor_previous := first_corner
	for len(graph[cursor]) == 3 {
		line = append(line, cursor)
		visited[cursor] = true
		for _, link := range graph[cursor] {
			if link != cursor_previous && len(graph[link]) < 4 {
				cursor_previous = cursor
				cursor = link
				break
			}
		}
	}
	line = append(line, cursor)
	visited[cursor] = true

	for len(grid) < int(math.Sqrt(float64(len(graph)))) {
		grid = append(grid, line)
		// fmt.Println(line)
		// Uncomment this to see the grid

		previous_line = line
		line = make([]int, 0)

		for _, id := range previous_line {
			for _, link := range graph[id] {
				if !visited[link] {
					line = append(line, link)
					visited[link] = true
				}
			}
		}
	}

	return grid
}

func part_b_general(input string, l1_absolute coords, l2_absolute coords, l3_absolute coords, target_id int) string {
	lights := parse_lights(input)
	light_grid := build_grid(lights)

	var l1_relative, l2_relative, l3_relative, target coords
	for y, row := range light_grid {
		for x, id := range row {
			if id == 1 {
				l1_relative = coords{x, y}
			}
			if id == 2 {
				l2_relative = coords{x, y}
			}
			if id == 3 {
				l3_relative = coords{x, y}
			}
			if id == target_id {
				target = coords{x, y}
			}
		}
	}
	//fmt.Println("Absolute:\t", l1_absolute, l2_absolute, l3_absolute, "??")
	//fmt.Println("Grid:\t\t", l1_relative, l2_relative, l3_relative, target)

	// Coerce l1_relative to be relative 0, 0
	// and adjust the other relative coords to match

	l2_relative.x -= l1_relative.x
	l2_relative.y -= l1_relative.y

	l3_relative.x -= l1_relative.x
	l3_relative.y -= l1_relative.y

	target.x -= l1_relative.x
	target.y -= l1_relative.y

	//fmt.Println("Relative:\t", "0,0", l2_relative, l3_relative, target)

	if (math.Abs(float64(l2_relative.x)) != math.Abs(float64(l2_absolute.x - l1_absolute.x))) {
		// x and y must be flipped
		l2_relative = l2_relative.Swap()
		l3_relative = l3_relative.Swap()
		target = target.Swap()
	}
	//fmt.Println("Swapped:\t", "0,0", l2_relative, l3_relative, target)

	if (l3_relative.x < 0) != ((l3_absolute.x - l1_absolute.x) < 0) || (l2_relative.x < 0) != ((l2_absolute.x - l1_absolute.x) < 0){
		l2_relative.x *= -1
		l3_relative.x *= -1
		target.x *= -1
	}
	//fmt.Println("X-inverted:\t", "0,0", l2_relative, l3_relative, target)

	if (l3_relative.y < 0) != ((l3_absolute.y - l1_absolute.y) < 0) || (l2_relative.y < 0) != ((l2_absolute.y - l1_absolute.y) < 0){
		l2_relative.y *= -1
		l3_relative.y *= -1
		target.y *= -1
	}

	//fmt.Println("Y-inverted:\t", "0,0", l2_relative, l3_relative, target)

	target.x = l1_absolute.x + target.x
	target.y = l1_absolute.y + target.y


	return target.String()
}

func PartBExample(input string) string {
	return part_b_general(input, coords{11, 20}, coords{10, 22}, coords{12, 20}, 7)
}

func PartB(input string) string {
	return part_b_general(input, coords{47, 30}, coords{29, 59}, coords{56, 35}, 2026)
}
