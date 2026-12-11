package utils

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Interval represents a left closed, right open interval [Lower, Upper).
type Interval struct {
	Lower int
	Upper int
}

// Compare compares two intervals.
//
// The lower bounds are compared first. If they are equal, the upper bounds are compared.
func (i Interval) Compare(rhs Interval) int {
	if st := cmp.Compare(i.Lower, rhs.Lower); st != 0 {
		return st
	}
	return cmp.Compare(i.Upper, rhs.Upper)
}

// Shift shifts the interval by the given offset.
func (i Interval) Shift(offset int) Interval {
	return Interval{i.Lower + offset, i.Upper + offset}
}

type Intervals []Interval

// Merge sorts and merges contiguous or overlapping intervals.
func (is Intervals) Merge() Intervals {
	if len(is) == 0 {
		return is
	}

	slices.SortFunc(is, func(l, r Interval) int { return l.Compare(r) })
	var result []Interval
	for _, i := range is {
		if len(result) == 0 || result[len(result)-1].Upper < i.Lower {
			result = append(result, i)
		} else if result[len(result)-1].Upper < i.Upper {
			result[len(result)-1].Upper = i.Upper
		}
	}
	return Intervals(result)
}

func (is Intervals) String() string {
	b := strings.Builder{}
	for _, iv := range is {
		for j := iv.Lower; j < iv.Upper; j++ {
			b.WriteString(strconv.Itoa(j))
			b.WriteString(" ")
		}
	}
	return b.String()[:b.Len()-1]
}

func (is Intervals) Len() int {
	count := 0
	for _, iv := range is {
		count += iv.Upper - iv.Lower
	}
	return count
}
