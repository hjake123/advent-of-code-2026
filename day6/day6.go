package day6

import (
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
