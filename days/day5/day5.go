package day5

import (
	"fmt"
	"strconv"
	"strings"
)


func a1(num, d int) int{
	s1 := strconv.Itoa(num)
	s2 := strconv.Itoa(d)
	n, _ := strconv.Atoi(s1+s2)
	return n
}

func a2(num, d int) int {
	return num * d
}

func a3(num, d int) int {
	return num / d
}

func a4(num, d, d2 int) int {
	s1 := strconv.Itoa(num)
	s2 := strconv.Itoa(d)
	b1, b2 := []byte(s1), []byte(strconv.Itoa(d2))
	m1, m2 := len(s1), len(s2)
	for i:= 0; i + m2-1 < m1; i++ {
		if s2 == s1[i:i+m2] {
			for j := range m2 {
				b1[i+j] = b2[j]
			}
			i += m2 - 1
		}
	}
	s3 := string(b1)
	n, _ := strconv.Atoi(s3)
	return n
}

func a5(num int) int {
	oct := strconv.FormatInt(int64(num), 8)
	soct,_ := strconv.Atoi(oct)
	return soct
}

func a6(num int) int {
	return num/10
}

type Operation struct {
	operation int
	params []int
}

func (op Operation)tostr() string {
	return fmt.Sprintf("function: %d\n params: %v\n", op.operation, op.params)
}

func applyOp(num int, op Operation) int {
	switch op.operation {
	case 1:
		return a1(num,  op.params[0])
	case 2:
		return a2(num,  op.params[0])
	case 3:
		return a3(num,  op.params[0])
	case 4:
		return a4(num,  op.params[0], op.params[1])
	case 5:
		return a5(num)
	case 6:
		return a6(num)
	default:
		return num
	}
}

func applyOpSafe(num int, op Operation) (int, bool) {
	var ans int
	switch op.operation {
	case 1:
		ans = a1(num,  op.params[0])
	case 2:
		ans = a2(num,  op.params[0])
	case 3:
		ans = a3(num,  op.params[0])
	case 4:
		ans = a4(num,  op.params[0], op.params[1])
	case 5:
		ans = a5(num)
	case 6:
		ans = a6(num)
	default:
		ans = num
	}
	if ans >= 10000 {
		return  num, false
	}
	return  ans, true
}

func dfs(num int, ops []Operation, depth int, mp map[int]int) {
	mp[num]++
	if depth >= 3 {
		return
	}
	for _, op := range ops {
		n2 := applyOp(num, op)
		dfs(n2, ops, depth+1, mp)
	}
}

func fulldfs(num int, ops []Operation, mp map[int]int) {
	if _ , exists := mp[num] ; exists{
		return
	}
	mp[num] = 1
	for _, op := range ops {
		n2, fg := applyOpSafe(num, op)
		if fg {
			fulldfs(n2, ops, mp)
		}
	}
} 

func debugOps(num int, ops []Operation) int {
	for _, op := range ops {
		num = applyOp(num, op)
	}
	return num
}

func Part1(input string) {
	// Implement the solution for day 5 part 1 here
	fmt.Println("Part 1 solution for day 5")
	words := strings.Split(input, " ")
	ops := make([]Operation, 0)
	for _, word := range words {
		os := word[1:len(word)-1]
		if os == "bksp" {
			ops = append(ops, Operation{6,make([]int,0)})
		} else if os == "oct" {
			ops = append(ops, Operation{5, make([]int, 0)})
		} else if os[0] == '*' {
			num, _ := strconv.Atoi(os[1:])
			ops = append(ops, Operation{2,[]int{num}})
		} else if os[0] == '/' {
			num, _ := strconv.Atoi(os[1:])
			ops = append(ops, Operation{3,[]int{num}})
		} else if strings.Contains(os, "->") {
			nms := strings.Split(os, "->")
			// fmt.Printf("%s %s\n", nms[0], nms[1])
			n1, _ := strconv.Atoi(nms[0])
			n2, _ := strconv.Atoi(nms[1])
			ops = append(ops, Operation{4, []int{n1, n2}})
		} else {
			nn, _ := strconv.Atoi(os)
			ops = append(ops,Operation{1, []int{nn}})
		}
	}
	for _, op:= range ops {
		fmt.Print(op.tostr())
	}
	mp := make(map[int]int)
	dfs(0,ops, 0, mp)
	sm := 0
	for k := range mp {
		sm += k
	}
	d1 := debugOps(0, []Operation{ops[3]})
	d2 := debugOps(d1, []Operation{ops[1], ops[0]})
	fmt.Printf("Debug ops: 0 %d %d\n",d1, d2 )
	fmt.Printf("ans: %d\n", sm)
}
func Part2(input string) {
	// Implement the solution for day 5 part 2 here
	fmt.Println("Part 2 solution for day 5")
	words := strings.Split(input, " ")
	ops := make([]Operation, 0)
	for _, word := range words {
		os := word[1:len(word)-1]
		if os == "bksp" {
			ops = append(ops, Operation{6,make([]int,0)})
		} else if os == "oct" {
			ops = append(ops, Operation{5, make([]int, 0)})
		} else if os[0] == '*' {
			num, _ := strconv.Atoi(os[1:])
			ops = append(ops, Operation{2,[]int{num}})
		} else if os[0] == '/' {
			num, _ := strconv.Atoi(os[1:])
			ops = append(ops, Operation{3,[]int{num}})
		} else if strings.Contains(os, "->") {
			nms := strings.Split(os, "->")
			// fmt.Printf("%s %s\n", nms[0], nms[1])
			n1, _ := strconv.Atoi(nms[0])
			n2, _ := strconv.Atoi(nms[1])
			ops = append(ops, Operation{4, []int{n1, n2}})
		} else {
			nn, _ := strconv.Atoi(os)
			ops = append(ops,Operation{1, []int{nn}})
		}
	}
	// for _, op:= range ops {
	// 	fmt.Print(op.tostr())
	// }
	mp := make(map[int]int)
	fulldfs(0,ops, mp)
	sm := 0
	for k := range mp {
		sm += k
	}
	fmt.Printf("ans: %d\n", sm)
}
