package main

import (
	_ "embed"
	"flag"
	"fmt"
	"regexp"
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

type button func(i int) int

func parseButtons(desc []string) []button {
	buttons := make([]button, 0, len(desc))
	re := regexp.MustCompile(`\d->\d`)

	for _, d := range desc {
		d = d[1 : len(d)-1]
		f := button(nil)
		switch {
		case d == "oct":
			f = func(i int) int {
				a := strconv.FormatInt(int64(i), 8)
				return utils.Must(strconv.Atoi(a))
			}
		case d == "bksp":
			f = func(i int) int {
				return i / 10
			}
		case d[0] == '*':
			f = func(i int) int {
				return i * utils.Must(strconv.Atoi(d[1:]))
			}
		case d[0] == '/':
			f = func(i int) int {
				return i / utils.Must(strconv.Atoi(d[1:]))
			}
		case re.MatchString(d):
			f = func(i int) int {
				s := strconv.Itoa(i)
				s = strings.ReplaceAll(s, d[0:1], d[3:4])
				return utils.Must(strconv.Atoi(s))
			}
		default:
			f = func(i int) int {
				v := utils.Must(strconv.Atoi(d))
				return i*10 + v
			}
		}
		buttons = append(buttons, f)
	}
	return buttons
}

func work(input string) {
	buttons := parseButtons(strings.Fields(input))
	p1(buttons)
	p2(buttons)
}

func p1(buttons []button) {
	vis := map[int]bool{0: true}
	q := [][2]int{{0, 0}}

	for len(q) > 0 {
		cur, step := q[0][0], q[0][1]
		q = q[1:]
		for _, b := range buttons {
			next := b(cur)
			if !vis[next] && step < 2 {
				q = append(q, [2]int{next, step + 1})
			}
			vis[next] = true
		}
	}

	sum := 0
	for k := range vis {
		sum += k
	}
	utils.Output(sum)
}

func p2(buttons []button) {
	vis := map[int]bool{0: true}
	q := []int{0}

	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, b := range buttons {
			next := b(cur)
			if next >= 10000 {
				continue
			}
			if !vis[next] {
				q = append(q, next)
				vis[next] = true
			}
		}
	}

	sum := 0
	for k := range vis {
		sum += k
	}
	utils.Output(sum)
}
