package main

import (
	_ "embed"
	"flag"
	"fmt"
	"regexp"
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
	insts := parseInput(input)

	part1(insts)
	part2(insts)
}

func part1(insts []Inst) {
	acc := 2026
	for _, inst := range insts {
		switch inst.cond {
		case '>':
			if acc <= inst.condOpr {
				continue
			}
		case '<':
			if acc >= inst.condOpr {
				continue
			}
		}

		if inst.cat == 0 {
			acc += inst.oprand
		} else {
			acc = inst.oprand - acc
		}
	}
	utils.Output(acc)
}

func part2(insts []Inst) {
	poss := utils.Intervals{{Lower: 2026, Upper: 2027}}

	lll := len(insts)

	for iii, inst := range slices.Backward(insts) {
		prev := utils.Intervals{}

		for _, v := range poss {
			var p utils.Interval
			if inst.cat == 0 {
				p.Lower = v.Lower - inst.oprand
				p.Upper = v.Upper - inst.oprand
			} else {
				p.Lower = inst.oprand - (v.Upper - 1)
				p.Upper = inst.oprand - v.Lower + 1
			}
			switch inst.cond {
			case '>':
				if p.Lower > inst.condOpr {
					prev = append(prev, p)
				} else if p.Upper > inst.condOpr {
					p.Lower = inst.condOpr + 1
					prev = append(prev, p)
				}

				if v.Upper <= inst.condOpr {
					prev = append(prev, v)
				} else if v.Lower <= inst.condOpr {
					v.Upper = inst.condOpr + 1
					prev = append(prev, v)
				}
			case '<':
				if p.Upper <= inst.condOpr {
					prev = append(prev, p)
				} else if p.Lower < inst.condOpr {
					p.Upper = inst.condOpr
					prev = append(prev, p)
				}

				if v.Lower >= inst.condOpr {
					prev = append(prev, v)
				} else if v.Upper > inst.condOpr {
					v.Lower = inst.condOpr
					prev = append(prev, v)
				}
			default:
				prev = append(prev, p)
			}
		}

		poss = prev.Merge()
		fmt.Printf("%d/%d %d (%d)\n", iii+1, lll, poss.Len(), len(poss))
	}

	// utils.Output(len(poss))
	utils.Output(poss.Len())
}

type Inst struct {
	cat    int
	oprand int

	cond    byte
	condOpr int
}

func parseInput(input string) []Inst {
	re := regexp.MustCompile(`^acc = (?:acc \+ (-?\d+)|(-?\d+) - acc)(?: if acc ([><]) (-?\d+))?$`)
	insts := []Inst{}

	for line := range strings.SplitSeq(input, "\n") {
		matches := re.FindStringSubmatch(line)
		inst := Inst{}

		if matches[1] != "" {
			inst.cat = 0
			inst.oprand = utils.Must(strconv.Atoi(matches[1]))
		} else {
			inst.cat = 1
			inst.oprand = utils.Must(strconv.Atoi(matches[2]))
		}

		if matches[3] != "" {
			inst.cond = matches[3][0]
			inst.condOpr = utils.Must(strconv.Atoi(matches[4]))
		}
		insts = append(insts, inst)
	}

	return insts
}
