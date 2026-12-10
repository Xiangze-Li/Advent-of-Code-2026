package main

import (
	_ "embed"
	"encoding/binary"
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
	regions := parseInput(input)

	// part1(regions)
	part2(regions)
}

func part1(regions []Region) {
	total := 1
	for _, region := range regions {
		cost := 0
	next_start:
		for _, start := range region.start {
			q := [][2]int{start}
			vis := map[[2]int]int{start: 0}

			for len(q) > 0 {
				cur := q[0]
				q = q[1:]

				for _, delta := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nextI, nextJ := cur[0]+delta[0], cur[1]+delta[1]
					next := [2]int{nextI, nextJ}
					if _, ok := vis[next]; ok {
						continue
					}
					switch region.grid[nextI][nextJ] {
					case '#':
						continue
					case 'S':
						cost += vis[cur] + 1
						continue next_start
					}
					vis[next] = vis[cur] + 1
					q = append(q, next)
				}
			}
		}
		total *= cost
	}

	utils.Output(total)
}

var directions = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func part2(regions []Region) {
	total := 1

	for _, region := range regions {
		total *= shortestMoves(region)
	}

	utils.Output(total)
}

// A robot's positions are numbered within its own reachable area. In the first
// example, the three @ positions give three such independent position spaces.
type robot struct {
	moves        [][4]int
	predecessors [][4][]int
	distance     []int
	target       int
}

func newRobot(region Region, start, target [2]int) robot {
	positions := [][2]int{start}
	indices := map[[2]int]int{start: 0}
	for i := 0; i < len(positions); i++ {
		for _, delta := range directions {
			next := [2]int{positions[i][0] + delta[0], positions[i][1] + delta[1]}
			if region.grid[next[0]][next[1]] == '#' {
				continue
			}
			if _, ok := indices[next]; !ok {
				indices[next] = len(positions)
				positions = append(positions, next)
			}
		}
	}

	targetIndex := indices[target]
	r := robot{
		moves:        make([][4]int, len(positions)),
		predecessors: make([][4][]int, len(positions)),
		distance:     make([]int, len(positions)),
		target:       targetIndex,
	}
	for i, pos := range positions {
		r.distance[i] = -1
		for direction, delta := range directions {
			next := [2]int{pos[0] + delta[0], pos[1] + delta[1]}
			nextIndex, ok := indices[next]
			if !ok {
				nextIndex = i
			}
			r.moves[i][direction] = nextIndex
			// A blocked move also contributes a predecessor: the same position.
			r.predecessors[nextIndex][direction] = append(r.predecessors[nextIndex][direction], i)
		}
	}

	r.distance[targetIndex] = 0
	queue := []int{targetIndex}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for direction := range directions {
			for _, prev := range r.predecessors[current][direction] {
				if r.distance[prev] == -1 {
					r.distance[prev] = r.distance[current] + 1
					queue = append(queue, prev)
				}
			}
		}
	}
	return r
}

// pairPattern stores exact distances when only these two robots matter.
// The pair (a, b) is flattened to a*width+b; -1 means unreachable.
type pairPattern struct {
	first, second int
	width         int
	distance      []int
}

func newPairPattern(first, second int, robots []robot) pairPattern {
	a, b := robots[first], robots[second]
	pattern := pairPattern{
		first:    first,
		second:   second,
		width:    len(b.moves),
		distance: make([]int, len(a.moves)*len(b.moves)),
	}
	for i := range pattern.distance {
		pattern.distance[i] = -1
	}

	target := a.target*pattern.width + b.target
	pattern.distance[target] = 0
	queue := []int{target}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		posA, posB := current/pattern.width, current%pattern.width
		// Both robots must have received the same direction. Using actual
		// predecessors also handles either robot being stopped by a wall.
		for direction := range directions {
			for _, prevA := range a.predecessors[posA][direction] {
				for _, prevB := range b.predecessors[posB][direction] {
					prev := prevA*pattern.width + prevB
					if pattern.distance[prev] == -1 {
						pattern.distance[prev] = pattern.distance[current] + 1
						queue = append(queue, prev)
					}
				}
			}
		}
	}
	return pattern
}

type jointSearch struct {
	robots   []robot
	patterns []pairPattern
	state    []int
	path     map[string]bool
}

// Every full solution also solves each individual and each pair. Their maximum
// distance is therefore a lower bound; their sum could count the same move twice.
func (s *jointSearch) heuristic() int {
	best := 0
	for i, r := range s.robots {
		distance := r.distance[s.state[i]]
		if distance < 0 {
			return -1
		}
		best = max(best, distance)
	}
	for _, pattern := range s.patterns {
		distance := pattern.distance[s.state[pattern.first]*pattern.width+s.state[pattern.second]]
		if distance < 0 {
			return -1
		}
		best = max(best, distance)
	}
	return best
}

// Self-delimiting varints make the tuple of position IDs a unique map key.
func (s *jointSearch) key() string {
	var key []byte
	for _, pos := range s.state {
		key = binary.AppendUvarint(key, uint64(pos))
	}
	return string(key)
}

func (s *jointSearch) move(direction int) {
	for i, r := range s.robots {
		s.state[i] = r.moves[s.state[i]][direction]
	}
}

func (s *jointSearch) search(depth, estimate, limit int) (int, bool) {
	// IDA*: depth is moves taken (g), estimate is a remaining lower bound (h),
	// and this iteration only explores states with g+h <= limit.
	if depth+estimate > limit {
		return depth + estimate, false
	}
	if estimate == 0 {
		return depth, true
	}

	type candidate struct {
		direction int
		estimate  int
		key       string
	}
	var candidates [4]candidate
	count := 0
	original := append([]int(nil), s.state...)
	for direction := range directions {
		s.move(direction)
		key := s.key()
		// Only the current DFS path is retained: revisiting it forms a cycle
		// that cannot improve a shortest solution.
		if !s.path[key] {
			estimate := s.heuristic()
			if estimate >= 0 {
				candidates[count] = candidate{direction, estimate, key}
				count++
			}
		}
		copy(s.state, original)
	}

	// Explore the most promising moves first within each IDA* threshold.
	for i := 1; i < count; i++ {
		for j := i; j > 0 && candidates[j].estimate < candidates[j-1].estimate; j-- {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
		}
	}

	// Return the smallest exceeded g+h so the next iteration skips no bound
	// at which a solution could first become reachable.
	nextLimit := int(^uint(0) >> 1)
	for _, next := range candidates[:count] {
		s.move(next.direction)
		s.path[next.key] = true
		result, found := s.search(depth+1, next.estimate, limit)
		delete(s.path, next.key)
		copy(s.state, original)
		if found {
			return result, true
		}
		nextLimit = min(nextLimit, result)
	}
	return nextLimit, false
}

func shortestMoves(region Region) int {
	s := jointSearch{
		robots: make([]robot, len(region.start)),
		state:  make([]int, len(region.start)),
		path:   make(map[string]bool),
	}
	for i := range s.robots {
		s.robots[i] = newRobot(region, region.start[i], region.end[i])
	}
	for i := range s.robots {
		for j := i + 1; j < len(s.robots); j++ {
			s.patterns = append(s.patterns, newPairPattern(i, j, s.robots))
		}
	}

	estimate := s.heuristic()
	if estimate < 0 {
		panic("no sequence reaches all targets")
	}
	// For at most two robots, the individual or pair distance is already exact.
	if len(s.robots) <= 2 {
		return estimate
	}

	s.path[s.key()] = true
	// Start at the lower bound and increase it only as far as the DFS requires.
	limit := estimate
	for {
		result, found := s.search(0, estimate, limit)
		if found {
			return result
		}
		if result == int(^uint(0)>>1) {
			panic("no sequence reaches all targets")
		}
		limit = result
	}
}

type Region struct {
	grid  [][]byte
	start [][2]int
	end   [][2]int
}

func parseInput(input string) []Region {
	ret := []Region{}
	for block := range strings.SplitSeq(input, "\n\n") {
		region := Region{}
		for i, line := range strings.Split(block, "\n") {
			b := []byte(line)
			for j, c := range b {
				if c == 'S' {
					region.end = append(region.end, [2]int{i, j})
				} else if c == '@' {
					region.start = append(region.start, [2]int{i, j})
					b[j] = '.'
				}
			}
			region.grid = append(region.grid, b)
		}
		ret = append(ret, region)
	}
	return ret
}
