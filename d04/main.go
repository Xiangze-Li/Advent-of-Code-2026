package main

import (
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

func work(input string) {
	p1 := 0
	for line := range strings.SplitSeq(input, "\n") {
		p1 += oneLine([]byte(line))
	}
	utils.Output(p1)

	huge := strings.ReplaceAll(input, "\n", "")
	utils.Output(oneLine([]byte(huge)))
}

var mask = map[byte]byte{
	'r': 0x1,
	'o': 0x2,
	'y': 0x4,
	'g': 0x8,
	'b': 0x10,
	'v': 0x20,
	'?': 0x40 - 1,
}

func oneLine(line []byte) int {
	for i := range line {
		line[i] = mask[line[i]]
	}

next_try:
	for lenInst := 1; lenInst <= len(line); lenInst++ {
		check := slices.Clone(line[:lenInst])

		for i := 0; i < len(line); i += lenInst {
			for j := 0; j < lenInst && i+j < len(line); j++ {
				check[j] &= line[i+j]
				if check[j] == 0 {
					continue next_try
				}
			}
		}

		return lenInst
	}
	panic("no valid length found")
}
