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
	conn := map[int]map[int]bool{}

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, "-", 2)
		left := utils.Must(strconv.Atoi(parts[0]))
		for r := range strings.SplitSeq(parts[1], ",") {
			right := utils.Must(strconv.Atoi(r))
			if conn[left] == nil {
				conn[left] = map[int]bool{}
			}
			conn[left][right] = true
			if conn[right] == nil {
				conn[right] = map[int]bool{}
			}
			conn[right][left] = true
		}
	}

	corners := map[int]bool{}
	edges := map[int]bool{}
	for k, v := range conn {
		if len(v) == 2 {
			corners[k] = true
			edges[k] = true
		} else if len(v) == 3 {
			edges[k] = true
		}
	}

	center := -1
	{
		q := [][2]int{}
		vis := map[int][2]int{}
		for k := range corners {
			q = append(q, [2]int{k, 0})
			vis[k] = [2]int{1, 0}
		}
		for len(q) > 0 {
			cur, dist := q[0][0], q[0][1]
			q = q[1:]

			dist++

			for neighbor := range conn[cur] {
				if v, exist := vis[neighbor]; exist {
					if dist < v[0] {
						panic("Shorter path?")
					} else if dist == v[0] {
						v[1]++
						vis[neighbor] = v
						if v[1] == 4 {
							if center != -1 {
								panic("second center?")
							}
							center = neighbor
						}
					}

					continue
				}

				vis[neighbor] = [2]int{dist, 1}
				q = append(q, [2]int{neighbor, dist})
			}
		}
	}
	utils.Output(center)

	{
		edge := []int{}

		{
			q := []int{}
			for k := range corners {
				edge = append(edge, k)
				for kk := range conn[k] {
					edge = append(edge, kk)
					q = append(q, kk)
					break
				}
				break
			}

			for len(q) > 0 {
				cur := q[0]
				q = q[1:]

				if _, ok := corners[cur]; ok {
					break
				}

				for n := range conn[cur] {
					if _, ok := edges[n]; !ok {
						continue
					}
					if slices.Contains(edge, n) {
						continue
					}
					edge = append(edge, n)
					q = append(q, n)
				}
			}
		}

		l := len(edge)

		printEdge := func() {
			for _, v := range edge {
				switch v {
				case 1, 2, 3:
					fmt.Printf(">%4d<", v)
				case center:
					fmt.Printf("#%4d#", v)
				case 2026:
					fmt.Printf("(%4d)", v)
				default:
					fmt.Printf(" %4d ", v)
				}
			}
			fmt.Println()
		}

		vis := map[int]bool{}
		for _, v := range edge {
			vis[v] = true
		}

		printEdge()
		for range l - 1 {
			for i, v := range edge {
				for n := range conn[v] {
					if vis[n] {
						continue
					}
					vis[n] = true
					edge[i] = n
				}
			}
			printEdge()
		}
	}
}
