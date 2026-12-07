package main

import (
	_ "embed"
	"flag"
	"fmt"
	"math/big"
	"regexp"
	"slices"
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

var (
	reAt      = regexp.MustCompile(`^(\w+) is at ([+-]?\d+),([+-]?\d+)$`)
	reFrom    = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	reBetween = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

type equation struct {
	coeff map[string]*big.Rat
	x, y  *big.Rat
}

type point struct {
	x, y *big.Rat
}

func (e *equation) add(name string, value *big.Rat) {
	if old, ok := e.coeff[name]; ok {
		value = new(big.Rat).Add(old, value)
	}
	if value.Sign() == 0 {
		delete(e.coeff, name)
	} else {
		e.coeff[name] = new(big.Rat).Set(value)
	}
}

func parseInst(line string) equation {
	if m := reAt.FindStringSubmatch(line); m != nil {
		e := equation{coeff: make(map[string]*big.Rat), x: new(big.Rat), y: new(big.Rat)}
		e.add(m[1], big.NewRat(1, 1))
		e.x.SetString(m[2])
		e.y.SetString(m[3])
		return e
	}
	if m := reFrom.FindStringSubmatch(line); m != nil {
		e := equation{coeff: make(map[string]*big.Rat), x: new(big.Rat), y: new(big.Rat)}
		e.add(m[1], big.NewRat(1, 1))
		e.add(m[4], big.NewRat(-1, 1))
		e.x.SetString(m[2])
		e.y.SetString(m[3])
		return e
	}
	if m := reBetween.FindStringSubmatch(line); m != nil {
		e := equation{coeff: make(map[string]*big.Rat), x: new(big.Rat), y: new(big.Rat)}
		e.add(m[1], big.NewRat(2, 1))
		e.add(m[2], big.NewRat(-1, 1))
		e.add(m[3], big.NewRat(-1, 1))
		return e
	}
	panic(fmt.Sprintf("unrecognized instruction: %s", line))
}

// subtract removes factor times the pivot equation from e.
func (e *equation) subtract(pivot *equation, factor *big.Rat) {
	factor = new(big.Rat).Set(factor)
	for name, value := range pivot.coeff {
		e.add(name, new(big.Rat).Neg(new(big.Rat).Mul(factor, value)))
	}
	e.x.Sub(e.x, new(big.Rat).Mul(factor, pivot.x))
	e.y.Sub(e.y, new(big.Rat).Mul(factor, pivot.y))
}

// solve returns exactly those points whose coordinates are uniquely determined.
func solve(input string) map[string]point {
	basis := make(map[string]*equation)
	for line := range strings.SplitSeq(input, "\n") {
		e := parseInst(line)
		for len(e.coeff) > 0 {
			pivot := ""
			for name := range e.coeff {
				if pivot == "" || name < pivot {
					pivot = name
				}
			}
			if row, ok := basis[pivot]; ok {
				e.subtract(row, e.coeff[pivot])
				continue
			}
			divisor := new(big.Rat).Set(e.coeff[pivot])
			for _, value := range e.coeff {
				value.Quo(value, divisor)
			}
			e.x.Quo(e.x, divisor)
			e.y.Quo(e.y, divisor)
			basis[pivot] = &e
			break
		}
		if len(e.coeff) == 0 && (e.x.Sign() != 0 || e.y.Sign() != 0) {
			panic(fmt.Sprintf("inconsistent equations: %s", line))
		}
	}

	pivots := make([]string, 0, len(basis))
	for pivot := range basis {
		pivots = append(pivots, pivot)
	}
	slices.Sort(pivots)
	for i := len(pivots) - 1; i >= 0; i-- {
		row := basis[pivots[i]]
		for j := i + 1; j < len(pivots); j++ {
			if factor, ok := row.coeff[pivots[j]]; ok {
				row.subtract(basis[pivots[j]], factor)
			}
		}
	}

	result := make(map[string]point)
	for name, row := range basis {
		if len(row.coeff) == 1 {
			result[name] = point{x: row.x, y: row.y}
		}
	}
	return result
}

func work(input string) {
	points := solve(input)
	for _, name := range []string{"SHOVEL", "X"} {
		if p, ok := points[name]; ok {
			utils.Outputf("%s,%s", p.x.RatString(), p.y.RatString())
		} else {
			fmt.Printf("%s: not uniquely determined\n", name)
		}
	}
}
