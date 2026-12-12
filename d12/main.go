package main

import (
	"container/heap"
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

const (
	sideTop = iota
	sideBottom
	sideLeft
	sideRight
	sideCount
)

const (
	inf        int64 = 1 << 60
	expansions       = 8
)

type room struct {
	rec []string
	mun []string
}

// sideDist[a][b] is the shortest distance inside a block from side a to side b.
type sideDist [sideCount][sideCount]int64

type edge struct {
	to int
	w  int64
}

type queueItem struct {
	dist int64
	node int
}

type priorityQueue []queueItem

func (q priorityQueue) Len() int           { return len(q) }
func (q priorityQueue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q priorityQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }

func (q *priorityQueue) Push(x any) {
	*q = append(*q, x.(queueItem))
}

func (q *priorityQueue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	*q = old[:n-1]
	return item
}

func work(input string) {
	rooms, size := parse(input)
	if _, ok := rooms['T']; !ok {
		panic(`room "T" not found`)
	}

	dist := make(map[byte]sideDist, len(rooms))
	for name, r := range rooms {
		dist[name] = mundaneDist(r, size)
	}

	// B_0 is one mundane room. The workshop starts from T's recursive diagram,
	// which is B_1, so eight recursive expansions end at B_9.
	for range expansions + 1 {
		next := make(map[byte]sideDist, len(rooms))
		for name, r := range rooms {
			next[name] = expand(r.rec, dist, size)
		}
		dist = next
	}

	utils.Output(dist['T'][sideLeft][sideRight])
}

func parse(input string) (map[byte]room, int) {
	lines := strings.Split(input, "\n")
	rooms := make(map[byte]room)
	size := 0

	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		if !strings.HasPrefix(line, `Room "`) || len(line) < 9 {
			panic("invalid room header: " + line)
		}
		name := line[6]

		i++
		var groups [][]string
		var cur []string
		for i < len(lines) {
			s := strings.TrimSpace(lines[i])
			if strings.HasPrefix(s, `Room "`) {
				break
			}
			if s == "" {
				if len(cur) > 0 {
					groups = append(groups, cur)
					cur = nil
				}
			} else {
				cur = append(cur, s)
			}
			i++
		}
		if len(cur) > 0 {
			groups = append(groups, cur)
		}
		if len(groups) != 2 {
			panic(fmt.Sprintf("room %q: expected 2 diagrams, got %d", name, len(groups)))
		}
		if size == 0 {
			size = len(groups[0])
		}
		for _, group := range groups {
			if len(group) != size {
				panic(fmt.Sprintf("room %q: expected %d rows, got %d", name, size, len(group)))
			}
			for _, row := range group {
				if len(row) != size {
					panic(fmt.Sprintf("room %q: row %q is not %d wide", name, row, size))
				}
			}
		}
		rooms[name] = room{rec: groups[0], mun: groups[1]}
	}

	if size == 0 || size%2 == 0 {
		panic("room size must be a positive odd number")
	}
	return rooms, size
}

// mundaneDist computes the distances between the four doors inside one
// mundane room.
func mundaneDist(r room, size int) sideDist {
	var result sideDist
	for a := range sideCount {
		for b := range sideCount {
			result[a][b] = inf
		}
	}

	mid := size / 2
	ports := [sideCount][2]int{
		{0, mid},
		{size - 1, mid},
		{mid, 0},
		{mid, size - 1},
	}

	for a := range sideCount {
		sy, sx := ports[a][0], ports[a][1]
		if r.mun[sy][sx] != '.' {
			panic(fmt.Sprintf("door %d is not empty", a))
		}

		d := make([]int64, size*size)
		for i := range d {
			d[i] = inf
		}
		start := sy*size + sx
		d[start] = 0
		queue := []int{start}
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			y, x := cur/size, cur%size
			for _, dir := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				ny, nx := y+dir[0], x+dir[1]
				if ny < 0 || ny >= size || nx < 0 || nx >= size {
					continue
				}
				if r.mun[ny][nx] != '.' {
					continue
				}
				next := ny*size + nx
				if d[next] != inf {
					continue
				}
				d[next] = d[cur] + 1
				queue = append(queue, next)
			}
		}

		for b := range sideCount {
			ty, tx := ports[b][0], ports[b][1]
			result[a][b] = d[ty*size+tx]
		}
	}

	return result
}

// expand computes the four-side distances of the block obtained by replacing
// every child room in rec with its already-expanded block.
func expand(rec []string, dist map[byte]sideDist, size int) sideDist {
	nodes := sideCount * size * size
	adj := make([][]edge, nodes)

	id := func(i, j, side int) int {
		return (i*size+j)*sideCount + side
	}

	for i := range size {
		for j := range size {
			sub, ok := dist[rec[i][j]]
			if !ok {
				panic(fmt.Sprintf("unknown room %q", rec[i][j]))
			}
			for a := range sideCount {
				for b := range sideCount {
					if a == b || sub[a][b] >= inf {
						continue
					}
					adj[id(i, j, a)] = append(adj[id(i, j, a)], edge{
						to: id(i, j, b),
						w:  sub[a][b],
					})
				}
			}
			if j+1 < size {
				adj[id(i, j, sideRight)] = append(adj[id(i, j, sideRight)], edge{
					to: id(i, j+1, sideLeft),
					w:  1,
				})
				adj[id(i, j+1, sideLeft)] = append(adj[id(i, j+1, sideLeft)], edge{
					to: id(i, j, sideRight),
					w:  1,
				})
			}
			if i+1 < size {
				adj[id(i, j, sideBottom)] = append(adj[id(i, j, sideBottom)], edge{
					to: id(i+1, j, sideTop),
					w:  1,
				})
				adj[id(i+1, j, sideTop)] = append(adj[id(i+1, j, sideTop)], edge{
					to: id(i, j, sideBottom),
					w:  1,
				})
			}
		}
	}

	var result sideDist
	for a := range sideCount {
		for b := range sideCount {
			result[a][b] = inf
		}
	}

	for src := range sideCount {
		d := make([]int64, nodes)
		for i := range d {
			d[i] = inf
		}

		q := &priorityQueue{}
		for k := range size {
			u := boundaryNode(id, size, src, k)
			d[u] = 0
			heap.Push(q, queueItem{dist: 0, node: u})
		}

		for q.Len() > 0 {
			item := heap.Pop(q).(queueItem)
			if item.dist != d[item.node] {
				continue
			}
			for _, e := range adj[item.node] {
				nd := item.dist + e.w
				if nd < d[e.to] {
					d[e.to] = nd
					heap.Push(q, queueItem{dist: nd, node: e.to})
				}
			}
		}

		for dst := range sideCount {
			for k := range size {
				u := boundaryNode(id, size, dst, k)
				if d[u] < result[src][dst] {
					result[src][dst] = d[u]
				}
			}
		}
	}

	return result
}

func boundaryNode(id func(i, j, side int) int, size, side, k int) int {
	switch side {
	case sideTop:
		return id(0, k, sideTop)
	case sideBottom:
		return id(size-1, k, sideBottom)
	case sideLeft:
		return id(k, 0, sideLeft)
	case sideRight:
		return id(k, size-1, sideRight)
	default:
		panic("invalid side")
	}
}
