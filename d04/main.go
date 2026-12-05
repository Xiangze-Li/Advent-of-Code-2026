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
	p1 := 0
	for line := range strings.SplitSeq(input, "\n") {
		p1 += oneLine(line)
	}
	utils.Output(p1)

	huge := strings.ReplaceAll(input, "\n", "")
	utils.Output(oneLine(huge))
}

func oneLine(line string) int {
	l := len(line)
	try := 1
next_try:
	for ; try <= l; try++ {
		for s := range try {
			i := s
			for i < l && line[i] == '?' {
				i += try
			}
			if i >= l {
				continue
			}
			c := line[i]
			for ; i < l; i += try {
				if line[i] != '?' && line[i] != c {
					continue next_try
				}
			}
		}
		break
	}
	return try
}
