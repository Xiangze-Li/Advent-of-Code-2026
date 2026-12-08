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

const offset = 100000000000000

func parse(input string) (seed string, start, length int) {
	sp := strings.Split(input, "\n")
	fmt.Sscanf(sp[0], "Seed: %s", &seed)
	fmt.Sscanf(sp[1], "Password start: %d", &start)
	fmt.Sscanf(sp[2], "Password length: %d", &length)
	return
}

func work(input string) {
	seed, start, length := parse(input)

	utils.Output(find(seed, start, length))
	utils.Output(find(seed, start+offset, length))
}

func find(seed string, start, length int) string {
	output := make([]byte, 0, length)
	for i := start - 1; i < start+length-1; i++ {
		output = append(output, seek(seed, i))
	}
	return string(output)
}

func seek(seed string, pos int) byte {
	if pos < len(seed) {
		return seed[pos]
	}
	pos -= len(seed)

	n := 1
	for ; n*(n-1)/2 <= pos; n++ {
	}
	n--
	pos -= n * (n - 1) / 2

	return seek(seed, 2*n-2-pos)
}
