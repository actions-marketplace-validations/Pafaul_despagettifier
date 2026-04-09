package main

import (
	"fmt"
)

// SortMode selects how analysis rows are ordered before printing.
type SortMode string

const (
	SortNone       SortMode = ""
	SortComplexity SortMode = "complexity"
	SortLine       SortMode = "line"
	SortName       SortMode = "name"
)

func parseSortMode(s string) (SortMode, error) {
	switch SortMode(s) {
	case SortNone, SortComplexity, SortLine, SortName:
		return SortMode(s), nil
	default:
		return SortNone, fmt.Errorf("invalid -sort %q: want empty, %q, %q, or %q",
			s, SortComplexity, SortLine, SortName)
	}
}
