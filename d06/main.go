package main

import (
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

func work(input string) {
	conn := map[int][]int{}

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, "-", 2)
		left := utils.Must(strconv.Atoi(parts[0]))
		for r := range strings.SplitSeq(parts[1], ",") {
			right := utils.Must(strconv.Atoi(r))
			idxR, findR := slices.BinarySearch(conn[left], right)
			if !findR {
				conn[left] = slices.Insert(conn[left], idxR, right)
			}
			idxL, findL := slices.BinarySearch(conn[right], left)
			if !findL {
				conn[right] = slices.Insert(conn[right], idxL, left)
			}
		}
	}

	corners := []int{}
	edges := []int{}
	for k, v := range conn {
		if len(v) == 2 {
			corners = append(corners, k)
			edges = append(edges, k)
		} else if len(v) == 3 {
			edges = append(edges, k)
		}
	}
	slices.Sort(corners)
	slices.Sort(edges)

	graph := []int{corners[0], conn[corners[0]][0]}

	{
		q := []int{graph[1]}

		for len(q) > 0 {
			cur := q[0]
			q = q[1:]

			if slices.Contains(corners, cur) {
				break
			}

			for _, n := range conn[cur] {
				if _, ok := slices.BinarySearch(edges, n); !ok {
					continue
				}
				if slices.Contains(graph, n) {
					continue
				}
				graph = append(graph, n)
				q = append(q, n)
			}
		}
	}

	l := len(graph)
	graph = slices.Grow(graph, l*l)

	vis := map[int]bool{}
	for _, v := range graph {
		vis[v] = true
	}

	anchor := [4][2]int{}

	for y := range l - 1 {
		for x := range l {
			cur := graph[y*l+x]
			for _, n := range conn[cur] {
				if vis[n] {
					continue
				}
				vis[n] = true
				graph = append(graph, n)
				switch n {
				case 1, 2, 3:
					anchor[n-1] = [2]int{x, y}
				case 2026:
					anchor[3] = [2]int{x, y}
				}
			}
		}
	}

	mid := l / 2
	utils.Output(graph[mid*l+mid])

	// anchor[0] ~ anchor[2] are coordinates for 1,2,3; which maps to real coords (47,30), (29,59), (56,35)
	// anchor[3] should output (41,37)
	dx12 := anchor[1][0] - anchor[0][0]
	dy12 := anchor[1][1] - anchor[0][1]
	dx2026 := anchor[3][0] - anchor[0][0]
	dy2026 := anchor[3][1] - anchor[0][1]

	var x, y int
	switch {
	case dx12 == -18 || dx12 == 18:
		if dy12 != -29 && dy12 != 29 {
			panic(fmt.Sprintf("unexpected anchor 2 offset: %d,%d", dx12, dy12))
		}
		x = 47 + dx2026*(-18/dx12)
		y = 30 + dy2026*(29/dy12)
	case dx12 == -29 || dx12 == 29:
		if dy12 != -18 && dy12 != 18 {
			panic(fmt.Sprintf("unexpected anchor 2 offset: %d,%d", dx12, dy12))
		}
		x = 47 + dy2026*(-18/dy12)
		y = 30 + dx2026*(29/dx12)
	default:
		panic(fmt.Sprintf("unexpected anchor 2 offset: %d,%d", dx12, dy12))
	}
	utils.Outputf("%d,%d", x, y)
}
