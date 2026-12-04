package day4

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseIntegers(line string) []int {
	var nums []int
	for _, word := range strings.Split(line, " ") {
		num, _ :=  strconv.Atoi(word)
		nums = append(nums,num)
	}
	return nums
}

func parseLines[T any](text string, parseLine func(string)[]T )[][]T {
	var grid [][]T
	for line := range strings.Lines(text) {
		rem := line
		if rem[len(line)-1] == '\n' {
			rem = line[:len(line) - 1]
		}
		grid = append(grid, parseLine(rem))		
	}
	return grid
}

func check(code string, pattern string) bool {
	i , j, n , m := 0,0, len(code), len(pattern)
	for {
		if i == n {
			break
		}
		if j == m {
			j = 0
		}
		if code[i] != pattern[j] && code[i] != '?' {
			return false;
		}
		i += 1
		j += 1
	}
	return true
}

func np(cur string) string {
	ord := "bgorvy"
	res := []byte(cur)
	cary, i := 1,len(cur) -1
	for ;cary>0 && i >=0 ; i-- {
		j := 0
		for ;j<6;j++ {
			if cur[i] == ord[j] {
				break
			}
		}
		j++;
		cary = 0
		if j == 6 {
			cary = 1
			j = 0
		}
		res[i] = ord[j]
	}
	return string(res)
}

func bruteforce(code string, ln int) bool {
	start := ""
	for i:= 0; i < ln; i++ {
		start += "b"
	}
	tot := math.Pow(6, float64(ln))
	for i:= 0.0 ; i<tot;i++{
		if check(code, start) {
			return true
		}
		if i +1.01 < tot {
			start = np(start)
		}
	}
	return false
} 
func optimal(code string, ln int) bool {
	for i:=0 ; i < min(ln, len(code));i++ {
		st := '?'
		for j := i ; j < len(code); j+=ln {
			if code[j] == '?' {
				continue
			}
			if st == '?' {
				st = rune(code[j])
			}
			if st != rune(code[j]) {
				return false
			}
		}
	}
	return true
} 

func Part1(input string) {
	// Implement the solution for day 4 part 1 here
	fmt.Println("Part 1 solution for day 4")
	// grid := parseLines(input, parseIntegers)
	// for i := range grid {
	// 	for j := range grid[i] {
	// 		fmt.Printf("%d\n", grid[i][j])
	// 	}
	// }
	res := 0
	for line := range strings.Lines(input) {
		rem := line
		if rem[len(line)-1] == '\n' {
			rem = line[:len(line) - 1]
		}
		k := 1
		for ;;k++ {
			if bruteforce(rem, k) {
				break
			}
		}
		res += k
	}
	fmt.Printf("ans: %d\n",res)
}

func Part2(input string) {
	// Implement the solution for day 4 part 2 here
	fmt.Println("Part 2 solution for day 4")
	barcode := ""
	for line := range strings.Lines(input) {
		rem := line
		if rem[len(line)-1] == '\n' {
			rem = line[:len(line) - 1]
		}
		barcode += rem
	}
	k := 1
	for ;;k++ {
		if optimal(barcode, k) {
			break
		}
	}
	fmt.Printf("ans: %d\n",k)
	
}
