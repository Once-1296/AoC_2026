package day8

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Part1(input string) {
	// Implement the solution for day 8 part 1 here
	fmt.Println("Part 1 solution for day 8")
	parts := strings.Split(input, "\n")
	seed := strings.Split(parts[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(parts[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(parts[2], " ")[2])
	end := start + length
	pass := seed
	// fmt.Printf("%d\n", end)
	for i := 1; len(pass) < end; i++ {
		part := []byte(pass[i-1 : i-1+i])
		for j := 0; j*2 < len(part); j++ {
			tmp := part[j]
			part[j] = part[len(part)-1-j]
			part[len(part)-1-j] = tmp
		}
		pass += string(part)
	}
	// fmt.Printf("%s\n", pass)
	// fmt.Printf("%d\n", len(pass))
	fmt.Printf("ans: %s\n", pass[start-1:end-1])
}

func dfs(index int64, seed string) byte{
	if index <= int64(len(seed)) {
		return seed[index-1]
	}
	k1 := math.Ceil(math.Sqrt(2*float64(index - int64(len(seed)))))
	if int64(k1*(k1-1)) >= 2*(index-int64(len(seed))) {
		k1--
	}
	ki64 := int64(k1)
	totlen := int64(len(seed)) + (ki64*(ki64+1))/2
	start := totlen - ki64 + 1
	indexpos := index - start + 1
	indexpos = ki64 - indexpos + 1
	actualpos := ki64 + indexpos - 1
	return dfs(actualpos, seed)
}

func Part2(input string) {
	// Implement the solution for day 8 part 2 here
	fmt.Println("Part 2 solution for day 8")
	parts := strings.Split(input, "\n")
	seed := strings.Split(parts[0], " ")[1]
	start,_ := strconv.Atoi(strings.Split(parts[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(parts[2], " ")[2])
	start64 := int64(start) + int64(100000000000000)
	res := ""
	for i := range length {
		ch := dfs(start64+int64(i), seed)
		res += string(ch)
	}
	fmt.Printf("ans: %s\n", res)
}
