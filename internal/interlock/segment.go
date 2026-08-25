package interlock

import (
	"fmt"
	"strconv"
)

func (ix *Interlock) SegmentFor(floor int) string {
	if ix.segments < 1 {
		return "s0"
	}
	index := ((floor - 1) % ix.segments) + 1
	return fmt.Sprintf("s%d", index)
}

func (ix *Interlock) AdjacentSegments(floor int) []string {
	base := ix.SegmentFor(floor)
	out := []string{base}
	num, err := strconv.Atoi(base[1:])
	if err != nil {
		return out
	}
	if num > 1 {
		out = append(out, fmt.Sprintf("s%d", num-1))
	}
	if num < ix.segments {
		out = append(out, fmt.Sprintf("s%d", num+1))
	}
	return out
}
