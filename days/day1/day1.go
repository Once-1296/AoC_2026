package day1
import (
	"fmt"
	"strconv"
	"strings"
)
func Part1(input string) {
	// Implement the solution for day 1 part 1 here
	fmt.Println("Part 1 solution for day 1")
	mp := make(map[int]int)
	// fmt.Printf("%s", input[:10])
	f1, f2, f3  := 0,0,0
	for line := range strings.Lines(input) {
		num,_ := strconv.Atoi(line[:len(line) - 1])
		if line[len(line)-1] != '\n' {
			num,_ = strconv.Atoi(line)
		}
		// fmt.Printf("%d %s",num, line)
		_, exists := mp[num]
		if !exists {
			mp[num] = 0
		}
		mp[num] += 1	
	}
	// fmt.Print("\n")
	for num,_ := range mp {
		// fmt.Printf("%d:%d ",num, mp[num])
		if mp[num] > f3 {
			f1, f2, f3 = f2, f3, mp[num]
		} else if mp[num] > f2 {
			f1,f2 = f2, mp[num]
		} else if mp[num] > f1 {
			f1 = mp[num]
		}
	}
	// fmt.Print("\n")
	prod := 1
	// fmt.Printf("%d %d %d\n", f1,f2, f3)
	for num, _ := range mp {
		if mp[num] == f3 {
			prod *= num
			f3 = -1
		} else if mp[num] == f2 {
			prod *=num
			f2 =-1
		} else if mp[num] == f1 {
			prod*=num
			f1 =-1
		}
	}
	fmt.Printf("Answer: %d\n", prod)
}

func Part2(input string) {
	// Implement the solution for day 1 part 2 here
	fmt.Println("Part 2 solution for day 1")
	mp := make(map[int]int)
	// fmt.Printf("%s", input[:10])
	f1, f2, f3  := 10000,10000,10000
	for line := range strings.Lines(input) {
		num,_ := strconv.Atoi(line[:len(line) - 1])
		if line[len(line)-1] != '\n' {
			num,_ = strconv.Atoi(line)
		}
		// fmt.Printf("%d %s",num, line)
		_, exists := mp[num]
		if !exists {
			mp[num] = 0
		}
		mp[num] += 1	
	}
	// fmt.Print("\n")
	for num,_ := range mp {
		// fmt.Printf("%d:%d ",num, mp[num])
		if mp[num] < f3 {
			f1, f2, f3 = f2, f3, mp[num]
		} else if mp[num] < f2 {
			f1,f2 = f2, mp[num]
		} else if mp[num] < f1 {
			f1 = mp[num]
		}
	}
	// fmt.Print("\n")
	prod := 1
	// fmt.Printf("%d %d %d\n", f1,f2, f3)
	for num, _ := range mp {
		if mp[num] == f3 {
			prod *= num
			f3 = -1
		} else if mp[num] == f2 {
			prod *=num
			f2 =-1
		} else if mp[num] == f1 {
			prod*=num
			f1 =-1
		}
	}
	fmt.Printf("Answer: %d\n", prod)
}