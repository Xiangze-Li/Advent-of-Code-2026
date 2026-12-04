package main

import (
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"slices"
	"strconv"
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

type counter struct {
	v, c int
}

func work(input string) {
	count := make([]counter, 0, 1000)
	for i := range 1000 {
		count = append(count, counter{v: i, c: 0})
	}

	for s := range strings.SplitSeq(input, "\n") {
		v := utils.Must(strconv.Atoi(s))
		count[v].c++
	}

	slices.SortFunc(count, func(l, r counter) int { return -cmp.Compare(l.c, r.c) })

	utils.Output(count[0].v * count[1].v * count[2].v)

	l := len(count)
	for count[l-1].c == 0 {
		l--
	}
	utils.Output(count[l-1].v * count[l-2].v * count[l-3].v)
}
