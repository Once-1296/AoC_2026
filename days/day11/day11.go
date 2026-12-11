package day11

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func parseInstruction(instr string, acc int) int {
	parts := strings.Split(instr, " if ")
	if len(parts) > 1 {
		condition := parts[1]
		conds := strings.Split(condition, " ")
		nm, _ := strconv.Atoi(conds[2])
		if conds[1] == ">" {
			if acc <= nm {
				return acc
			}
		} else {
			if acc >= nm {
				return acc
			}
		}
	}
	assignment := strings.Split(parts[0], " = ")
	// fmt.Printf("%s %s\n", instr, parts[0])
	RHS := strings.Split(assignment[1], " ")
	if RHS[0] == "acc" {
		X, _ := strconv.Atoi(RHS[2])
		return acc + X
	} else {
		X, _ := strconv.Atoi(RHS[0])
		return X - acc
	}
}

type Range struct {
	L int
	R int
}

func (rng Range) Coverage() int { return rng.R - rng.L + 1 }

func changeRanges(ranges []Range, OpType, Z int) []Range {
	if len(ranges) == 0 {
		return []Range{}
	}
	newRanges := []Range{}
	for _, rng := range ranges {
		LF, RG := rng.L, rng.R
		if OpType <= 3 {
			LF, RG = LF-Z, RG-Z
		} else {
			LF, RG = Z-RG, Z-LF
		}
		newRanges = append(newRanges, Range{LF, RG})
	}
	return newRanges
}

func mergeRanges(ranges []Range) []Range {
	if len(ranges) == 0 {
		return []Range{}
	}
	slices.SortFunc(ranges, func(rngA, rngB Range) int {
		if rngA.L == rngB.L {
			return cmp.Compare(rngB.R, rngA.R)
		}
		return cmp.Compare(rngA.L, rngB.L)
	})
	mergedRanges := []Range{}
	rollingR := ranges[0].R
	rollingL := ranges[0].L
	for _, rng := range ranges {
		if rng.L > rollingR + 1{
			mergedRanges = append(mergedRanges, Range{rollingL, rollingR})
			rollingL = rng.L
			rollingR = rng.R
		}
		rollingR = max(rollingR, rng.R)
	} 
	mergedRanges = append(mergedRanges, Range{rollingL, rollingR})
	return mergedRanges
}

func traverseBack(instr string, ranges []Range) []Range {
	if len(ranges) == 0 {
		return []Range{}
	}
	rangeToNotChange := []Range{}
	rangeToChange := ranges
	parts := strings.Split(instr, " if ")
	assignment := strings.Split(parts[0], " = ")
	// fmt.Printf("%s %s\n", instr, parts[0])
	var Z int
	RHS := strings.Split(assignment[1], " ")
	if RHS[0] == "acc" {
		Z, _ = strconv.Atoi(RHS[2])
	} else {
		Z, _ = strconv.Atoi(RHS[0])
	}
	var X int
	var OpType int
	if RHS[0] == "acc" {
		OpType = 1
	} else {
		OpType = 4
	}
	if len(parts) > 1 {
		condition := parts[1]
		conds := strings.Split(condition, " ")
		X, _ = strconv.Atoi(conds[2])
		if conds[1] == ">" {
			OpType += 1
			if RHS[0] == "acc" {
				rangeToChange = []Range{}
				for _, rng := range ranges {
					if rng.L <= X {
						R2 := min(rng.R, X)
						rangeToNotChange = append(rangeToNotChange, Range{rng.L, R2})
					}
					if rng.R > X+Z {
						L2 := max(rng.L, X+Z+1)
						rangeToChange = append(rangeToChange, Range{L2, rng.R})
					}
				}
			} else {
				rangeToChange = []Range{}
				for _, rng := range ranges {
					if rng.L <= X {
						R2 := min(rng.R, X)
						rangeToNotChange = append(rangeToNotChange, Range{rng.L, R2})
					}
					if rng.L < Z-X {
						R2 := min(rng.R, Z-X-1)
						rangeToChange = append(rangeToChange, Range{rng.L, R2})
					}
				}
			}
		} else {
			OpType += 2
			if RHS[0] == "acc" {
				rangeToChange = []Range{}
				for _, rng := range ranges {
					if rng.R >= X {
						L2 := max(rng.L, X)
						rangeToNotChange = append(rangeToNotChange, Range{L2, rng.R})
					}
					if rng.L < X+Z {
						R2 := min(rng.R, X+Z-1)
						rangeToChange = append(rangeToChange, Range{rng.L, R2})
					}
				}
			} else {
				rangeToChange = []Range{}
				for _, rng := range ranges {
					if rng.R >= X {
						L2 := max(rng.L, X)
						rangeToNotChange = append(rangeToNotChange, Range{L2, rng.R})
					}
					if rng.R > Z-X {
						L2 := max(rng.L, Z-X+1)
						rangeToChange = append(rangeToChange, Range{L2, rng.R})
					}
				}
			}
		}
	}
	changedRanges := changeRanges(rangeToChange, OpType, Z)
	allNewRanges := rangeToNotChange
	for _, rng := range changedRanges {
		allNewRanges = append(allNewRanges, rng)
	}
	return mergeRanges(allNewRanges)
}

func Part1(input string) {
	// Implement the solution for day 11 part 1 here
	fmt.Println("Part 1 solution for day 11")
	acc := 2026
	for _, line := range strings.Split(input, "\n") {
		acc = parseInstruction(line, acc)
	}
	fmt.Printf("ans: %d\n", acc)
}

func Part2(input string) {
	// Implement the solution for day 11 part 2 here
	fmt.Println("Part 2 solution for day 11")
	lines := strings.Split(input, "\n")
	for lf, rg := 0, len(lines)-1; lf < rg; {
		tmp := lines[lf]
		lines[lf] = lines[rg]
		lines[rg] = tmp
		lf++
		rg--
	}
	initRanges := []Range{{2026, 2026}}
	for _, line := range lines {
		initRanges = traverseBack(line, initRanges)
	}
	tot := 0
	for _, rng := range initRanges {
		tot += rng.Coverage()
	}
	fmt.Printf("ans: %d\n", tot)
}
