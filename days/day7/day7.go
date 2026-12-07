package day7

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	x float64
	y float64
}

type Info struct {
	InfoType int // 1 -> direct, 2-> one ref, 3 -> 2 refs
	ref1     string
	ref2     string
	source   string
	coords   Point
}

func parseInfo(line string) []Info {
	words := strings.Split(line, " ")
	if words[2] == "between" {
		return []Info{Info{3, words[3], words[5], words[0], Point{}}}
	} else if words[2] == "at" {
		coords := strings.Split(words[3], ",")
		x, _ := strconv.ParseFloat(coords[0], 64)
		y, _ := strconv.ParseFloat(coords[1], 64)
		return []Info{Info{1, "", "", words[0], Point{x, y}}}
	} else {
		coords := strings.Split(words[2], ",")
		x, _ := strconv.ParseFloat(coords[0], 64)
		y, _ := strconv.ParseFloat(coords[1], 64)
		return []Info{Info{2, words[4], "", words[0], Point{x, y}}}
	}
}

func parseLines[T any](text string, parseLine func(string) []T) [][]T {
	var grid [][]T
	for line := range strings.Lines(text) {
		rem := line
		if rem[len(line)-1] == '\n' {
			rem = line[:len(line)-1]
		}
		grid = append(grid, parseLine(rem))
	}
	return grid
}

func linehelper(row []float64) (float64, error) {
	n := len(row) - 1
	for i := range n {
		if (row[i] == 0) == (i == 0) {
			return 0.0, fmt.Errorf("Could not find unique solution\n")
		} 
	}
	return row[n]/row[0], nil
}

func solve(XAB [][]float64) (float64, error) {
	index := len(XAB[0]) - 1
	xi :=  len(XAB) - 1
	// fmt.Printf("rows: %d, vars: %d\n", len(XAB), index)
	for i := range index {
		if xi < 0 {
			break
		}
		i2 := index - 1 - i
		j := xi
		for ; j >= 0; j-- {
			if XAB[j][i2] != 0.0 {
				break
			}
		}
		if j >= 0 {
			tmp := XAB[j]
			XAB[j] = XAB[xi]
			XAB[xi] = tmp
			for k := range xi {
				kk := xi - 1 - k
				ml := XAB[kk][i2] / XAB[xi][i2]
				for ll := range index + 1 {
					XAB[kk][ll] -= ml * XAB[xi][ll]
				}
			}
			if i2 == 0 {
				return linehelper(XAB[xi])
			}
			xi--
		}
	}
	return 0.0, fmt.Errorf("No solution\n")
}

func common(input string, word string) Point {
	info := parseLines(input, parseInfo)
	mp := make(map[string]int)
	rmp := make(map[int]string)
	mp[word] = 0
	rmp[0] = word
	index := 1
	for _, Info := range info {
		if _, exists := mp[Info[0].source]; !exists {
			mp[Info[0].source] = index
			rmp[index] = Info[0].source
			index++
		}
		if Info[0].ref1 != "" {
			if _, exists := mp[Info[0].ref1]; !exists {
				mp[Info[0].ref1] = index
				rmp[index] = Info[0].ref1
				index++
			}
		}
		if Info[0].ref2 != "" {
			if _, exists := mp[Info[0].ref2]; !exists {
				mp[Info[0].ref2] = index
				rmp[index] = Info[0].ref2
				index++
			}
		}
	}
	XAB := make([][]float64, 0)
	YAB := make([][]float64, 0)
	for _, Infos := range info {
		INFO := Infos[0]
		eqnX, eqnY := make([]float64, index+1), make([]float64, index+1)
		if INFO.InfoType == 1 {
			P1 := INFO.coords
			is := mp[INFO.source]
			eqnX[is]++
			eqnY[is]++
			eqnX[index], eqnY[index] = P1.x, P1.y
		} else if INFO.InfoType == 2 {
			P1 := INFO.coords
			is := mp[INFO.source]
			ir1 := mp[INFO.ref1]
			eqnX[is]++
			eqnY[is]++
			eqnX[ir1]--
			eqnY[ir1]--
			eqnX[index], eqnY[index] = P1.x, P1.y
		} else {
			is := mp[INFO.source]
			ir1 := mp[INFO.ref1]
			ir2 := mp[INFO.ref2]
			eqnX[is], eqnY[is], eqnX[ir1] = eqnX[is]+2, eqnY[is]+2, eqnX[ir1]-1
			eqnY[ir1], eqnX[ir2], eqnY[ir2] = eqnY[ir1]-1, eqnX[ir2]-1, eqnY[ir2]-1
			eqnX[index], eqnY[index] = 0.0, 0.0
		}
		XAB = append(XAB, eqnX)
		YAB = append(YAB, eqnY)
	}
	ptX, err1 := solve(XAB)
	ptY, err2 := solve(YAB)
	if err1 != nil {
		fmt.Printf("Error: %s", err1.Error())
	}
	if err2 != nil {
		fmt.Printf("Error: %s", err2.Error())
	}
	return Point{ptX, ptY}
}
func Part1(input string) {
	// Implement the solution for day 7 part 1 here
	fmt.Println("Part 1 solution for day 7")
	loc := common(input, "SHOVEL")
	fmt.Printf("ans: %f,%f\n", loc.x, loc.y)

	// for i := range index {
	// 	fmt.Printf("%s: %d %d\n", rmp[i], locs[i].x, locs[i].y)
	// }
}

func Part2(input string) {
	// Implement the solution for day 7 part 2 here
	fmt.Println("Part 2 solution for day 7")
	loc := common(input, "X")
	fmt.Printf("ans: %f,%f\n", loc.x, loc.y)
}
