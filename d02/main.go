package main

import (
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"slices"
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

var cycle = map[rune]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func work(input string) {
	p1(input)
	p2(input)
}

func p1(input string) {
	loc := 0
	base := 0

	for _, c := range input {
		target := cycle[c] + base
		if target <= loc {
			base += 6
			target += 6
		}
		loc = target
	}

	utils.Output(loc)
}

func p2(input string) {
	cmds := make([]int, 0, len(input))
	for _, c := range input {
		cmds = append(cmds, cycle[c])
	}
	slices.SortFunc(cmds, func(l, r int) int { return -cmp.Compare(l, r) })

	dist := 0
	loc := 6

	for _, cmd := range cmds {
		if cmd == loc {
			dist += 6
		} else {
			dist += 6 - (loc - cmd)
			loc = cmd
		}
	}

	utils.Output(dist)
}
