package part1

import (
	"sort"

	c "github.com/jerpa/adventofcode2026/common"
)

func Part1(data []string) int {

	m := map[int]int{}
	for _, v := range data {
		m[c.GetInt(v)]++
	}
	type kv struct {
		key   int
		value int
	}
	d := []kv{}
	for k, v := range m {
		d = append(d, kv{k, v})
	}
	sort.Slice(d, func(i, j int) bool {
		return d[i].value > d[j].value
	})
	return d[0].key * d[1].key * d[2].key

}
