package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/Xiangze-Li/Advent-of-Code-2026/utils"
)

var (
	//go:embed input.txt
	input string

	//go:embed example.txt
	example string

	_ = utils.Must[int]
)

func main() {
	useExample := flag.Bool("ex", false, "Use example")
	flag.Parse()

	example = strings.TrimSpace(example)
	input = strings.TrimSpace(input)

	ts := time.Now()
	if *useExample {
		work(example)
	} else {
		work(input)
	}
	elapsed := time.Since(ts)
	fmt.Printf("Elapsed time: %v\n", elapsed)
}

func work(input string) {
	p1(input)
	p2(input)
}

func p1(input string) {
	pairs := map[[2]int]map[int]bool{}

	for x, line := range strings.Fields(input) {
		tree := make([]int, 0, len(line))
		for y, c := range line {
			if c == '#' {
				tree = append(tree, y)
			}
		}
		for i, y1 := range tree {
			for _, y2 := range tree[i+1:] {
				pair := [2]int{y1, y2}
				if _, ok := pairs[pair]; !ok {
					pairs[pair] = map[int]bool{}
				}
				pairs[pair][x] = true
			}
		}
	}

	comb := 0
	for pair, x := range pairs {
		l := pair[1] - pair[0]
		for x1 := range x {
			if _, ok := x[x1+l]; ok {
				comb++
			}
		}
	}

	utils.Output(comb)
}

func p2(input string) {
	trees := [][2]int{}
	treesMap := map[[2]int]bool{}

	for x, line := range strings.Fields(input) {
		for y, c := range line {
			if c == '#' {
				trees = append(trees, [2]int{x, y})
				treesMap[[2]int{x, y}] = true
			}
		}
	}

	count := 0

	for _, t1 := range trees {
		for _, t2 := range trees {
			deltaX := t2[0] - t1[0]
			deltaY := t2[1] - t1[1]

			if deltaX < 0 || deltaY <= 0 {
				continue
			}

			t3 := [2]int{t2[0] + deltaY, t2[1] - deltaX}
			t4 := [2]int{t3[0] - deltaX, t3[1] - deltaY}

			if treesMap[t3] && treesMap[t4] {
				count++
			}
		}
	}

	utils.Output(count)
}
