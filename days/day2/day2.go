package day2

import (
	"fmt"
)

func Part1(input string) {
	fmt.Print("Day 2 Part 1 answer: \n")
	pat := "roygbvroygbv"
	pos := 0
	tot := 0
	for i := range input {
		ii := pos + 1
		for {
			if pat[ii] == input[i] {
				break
			}
			ii += 1
		}
		tot += ii - pos
		pos = ii
		if pos > 5 {
			pos -= 6
		}
	}
	fmt.Printf("%d\n", tot)
}

func Part2(input string) {
	fmt.Print("Day 2 Part 2 answer: \n")
	ord := "rvbgyo"
	mp := make(map[byte]int)
	for i := range ord {
		mp[ord[i]] = 0
	}
	for i := range input {
		mp[input[i]] += 1
	}
	tot , pos := 0, 0
	pat := "roygbvroygbv"
	for i := range ord {
		fq := mp[ord[i]]
		if fq <= 0 {
			continue
		}
		tot += (fq - 1) * 6
		ii := pos + 1
		for {
			if pat[ii] == ord[i] {
				break
			}
			ii += 1
		}
		tot += ii - pos
		pos = ii
		if pos > 5 {
			pos -= 6
		}
	}
	fmt.Printf("%d\n", tot)
}
