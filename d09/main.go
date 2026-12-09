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

type Conn int

const (
	Left Conn = 1 << iota
	Right
	Up
	Down
	Unknown

	LR = Left | Right
	UD = Up | Down
	LU = Left | Up
	RU = Right | Up
	LD = Left | Down
	RD = Right | Down

	None Conn = 0
	Mask Conn = Left | Right | Up | Down
)

var cost = map[Conn]int{
	None:    0,
	Unknown: 0,
	UD:      2,
	LR:      3,
	RD:      5,
	LD:      7,
	RU:      11,
	LU:      13,
}

func work(input string) {
	lenI, lenJ, grid := parse(input)

	grid = part1(lenI, lenJ, grid)

	total := 0
	for i := range lenI {
		for j := range lenJ {
			total += (1 + 1000*j + i) * cost[grid[i][j]]
		}
	}
	utils.Output(total)

	grid = part2(lenI, lenJ, grid)

	total = 0
	for i := range lenI {
		for j := range lenJ {
			total += (1 + 1000*j + i) * cost[grid[i][j]]
		}
	}
	utils.Output(total)
}

func parse(input string) (int, int, [][]Conn) {
	lines := strings.Split(input, "\n")
	lenI, lenJ := len(lines), len(lines[0])
	grid := make([][]Conn, lenI)
	for i := range grid {
		grid[i] = make([]Conn, lenJ)
		for j, c := range lines[i] {
			switch c {
			case '#':
				grid[i][j] = None
			case '.':
				grid[i][j] = Unknown
			case '-':
				grid[i][j] = LR
			case '|':
				grid[i][j] = UD
			case 'J':
				grid[i][j] = LU
			case 'L':
				grid[i][j] = RU
			case '7':
				grid[i][j] = LD
			case 'F':
				grid[i][j] = RD
			}
		}
	}
	return lenI, lenJ, grid
}

func part1(lenI, lenJ int, grid [][]Conn) [][]Conn {
	for {
		changed := false
		for i := range lenI {
			for j := range lenJ {
				if grid[i][j] != Unknown {
					continue
				}

				conn := None
				certainConn := 0
				block := None
				certainBlock := 0

				if i == 0 {
					block |= Up
					certainBlock++
				} else if grid[i-1][j] == Unknown {
				} else if grid[i-1][j]&Down == 0 {
					block |= Up
					certainBlock++
				} else {
					conn |= Up
					certainConn++
				}

				if j == 0 {
					block |= Left
					certainBlock++
				} else if grid[i][j-1] == Unknown {
				} else if grid[i][j-1]&Right == 0 {
					block |= Left
					certainBlock++
				} else {
					conn |= Left
					certainConn++
				}

				if i == lenI-1 {
					block |= Down
					certainBlock++
				} else if grid[i+1][j] == Unknown {
				} else if grid[i+1][j]&Up == 0 {
					block |= Down
					certainBlock++
				} else {
					conn |= Down
					certainConn++
				}

				if j == lenJ-1 {
					block |= Right
					certainBlock++
				} else if grid[i][j+1] == Unknown {
				} else if grid[i][j+1]&Left == 0 {
					block |= Right
					certainBlock++
				} else {
					conn |= Right
					certainConn++
				}

				if certainBlock == 2 {
					grid[i][j] = Mask - block
					changed = true
				} else if certainConn == 2 {
					grid[i][j] = conn
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return grid
}

func part2(lenI, lenJ int, grid [][]Conn) [][]Conn {
	shapes := [...]Conn{None, LR, UD, LU, RU, LD, RD}
	s := loopSolver{
		domains:   make([]uint8, lenI*lenJ),
		neighbors: make([][4]int, lenI*lenJ),
	}
	directions := [...]Conn{Up, Down, Left, Right}
	for k, direction := range directions {
		for n, shape := range shapes {
			if shape&direction != 0 {
				s.with[k] |= 1 << n
			}
		}
	}
	for i := range lenI {
		for j := range lenJ {
			v := i*lenJ + j
			s.neighbors[v] = [4]int{-1, -1, -1, -1}
			if i > 0 {
				s.neighbors[v][0] = v - lenJ
			}
			if i+1 < lenI {
				s.neighbors[v][1] = v + lenJ
			}
			if j > 0 {
				s.neighbors[v][2] = v - 1
			}
			if j+1 < lenJ {
				s.neighbors[v][3] = v + 1
			}
			if grid[i][j] == Unknown {
				s.domains[v] = 0x7e
			} else {
				for n, shape := range shapes {
					if shape == grid[i][j] {
						s.domains[v] = 1 << n
					}
				}
			}
			if grid[i][j] != None {
				s.total++
			}
		}
	}

	queue := make([]int, len(s.domains))
	for v := range queue {
		queue[v] = v
	}
	if !s.search(queue) {
		panic("no single-loop configuration exists")
	}
	for i := range lenI {
		for j := range lenJ {
			domain := s.domains[i*lenJ+j]
			for n, shape := range shapes {
				if domain == 1<<n {
					grid[i][j] = shape
					break
				}
			}
		}
	}
	return grid
}

type domainChange struct {
	cell   int
	domain uint8
}

type loopSolver struct {
	domains   []uint8
	neighbors [][4]int
	with      [4]uint8
	total     int
	changes   []domainChange
}

func (s *loopSolver) restrict(v int, domain uint8, queue *[]int) bool {
	domain &= s.domains[v]
	if domain == s.domains[v] {
		return domain != 0
	}
	s.changes = append(s.changes, domainChange{v, s.domains[v]})
	s.domains[v] = domain
	*queue = append(*queue, v)
	return domain != 0
}

func (s *loopSolver) search(queue []int) bool {
	if !s.propagate(queue) {
		return false
	}
	best, bestCount := -1, 7
	for v, domain := range s.domains {
		count := 0
		for d := domain; d != 0; d &= d - 1 {
			count++
		}
		if count > 1 && count < bestCount {
			best, bestCount = v, count
		}
	}
	if best == -1 {
		return true
	}
	choices := s.domains[best]
	for choices != 0 {
		choice := choices & -choices
		choices &^= choice
		mark := len(s.changes)
		var next []int
		if s.restrict(best, choice, &next) && s.search(next) {
			return true
		}
		for i := len(s.changes) - 1; i >= mark; i-- {
			change := s.changes[i]
			s.domains[change.cell] = change.domain
		}
		s.changes = s.changes[:mark]
	}
	return false
}

func (s *loopSolver) propagate(queue []int) bool {
	opposite := [...]int{1, 0, 3, 2}
	for {
		for len(queue) > 0 {
			v := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			domain := s.domains[v]
			if domain == 0 {
				return false
			}
			for dir, neighbor := range s.neighbors[v] {
				if neighbor == -1 {
					if !s.restrict(v, ^s.with[dir], &queue) {
						return false
					}
					domain = s.domains[v]
					continue
				}
				allowed := uint8(0)
				if domain&s.with[dir] != 0 {
					allowed |= s.with[opposite[dir]]
				}
				if domain & ^s.with[dir] != 0 {
					allowed |= ^s.with[opposite[dir]]
				}
				if !s.restrict(neighbor, allowed, &queue) {
					return false
				}
			}
		}

		// Forced edges form paths; closing one early would create a separate loop.
		parent := make([]int, len(s.domains))
		size := make([]int, len(s.domains))
		for v := range parent {
			parent[v], size[v] = v, 1
		}
		root := func(v int) int {
			for parent[v] != v {
				v = parent[v]
			}
			return v
		}
		for v, domain := range s.domains {
			for _, dir := range [...]int{1, 3} {
				n := s.neighbors[v][dir]
				if n == -1 || domain & ^s.with[dir] != 0 {
					continue
				}
				a, b := root(v), root(n)
				if a == b {
					if size[a] != s.total {
						return false
					}
				} else {
					if size[a] < size[b] {
						a, b = b, a
					}
					parent[b] = a
					size[a] += size[b]
				}
			}
		}
		for v, domain := range s.domains {
			for _, dir := range [...]int{1, 3} {
				n := s.neighbors[v][dir]
				if n == -1 || domain&s.with[dir] == 0 || domain & ^s.with[dir] == 0 {
					continue
				}
				a := root(v)
				if a == root(n) && size[a] < s.total {
					if !s.restrict(v, ^s.with[dir], &queue) {
						return false
					}
				}
			}
		}
		if len(queue) == 0 {
			return s.connected()
		}
	}
}

func (s *loopSolver) connected() bool {
	start := -1
	for v, domain := range s.domains {
		if domain != 1 {
			start = v
			break
		}
	}
	if start == -1 {
		return false
	}
	seen := make([]bool, len(s.domains))
	seen[start] = true
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for dir, n := range s.neighbors[v] {
			if n != -1 && !seen[n] && s.domains[v]&s.with[dir] != 0 {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return len(queue) == s.total
}
