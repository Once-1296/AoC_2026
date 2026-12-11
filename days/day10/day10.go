package day10

import (
	"container/heap"
	"encoding/binary"
	"fmt"
	"strings"
)

func solveMaze(maze string) int {
	grid := make([][]byte, 0)
	rows := strings.Split(maze, "\n")
	for _, row := range rows {
		grid = append(grid, []byte(row))
	}
	tot := 0
	ct := 0
	spc := 0
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] != byte('#') {
				spc++
			}
			if grid[i][j] == byte('@') {
				ct++
				Q := make([][]int, 0)
				Q = append(Q, []int{i, j, 0})
				dirs := [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
				mp := make(map[int]int)
				mp[i+j*len(grid)] = 1
				res := -1
				for k := 0; k < len(Q); k++ {
					ii, jj, dd := Q[k][0], Q[k][1], Q[k][2]
					for _, dir := range dirs {
						i2, j2 := ii+dir[0], jj+dir[1]
						if i2 < 0 || j2 < 0 || i2 >= len(grid) || j2 >= len(grid[0]) {
							continue
						}
						if grid[i2][j2] == byte('#') {
							continue
						}
						if mp[i2+j2*len(grid)] == 1 {
							continue
						}
						if grid[i2][j2] == byte('S') {
							grid[i2][j2] = byte('.')
							res = dd + 1
							break
						}
						mp[i2+j2*len(grid)] = 1
						Q = append(Q, []int{i2, j2, dd + 1})
					}
					if res != -1 {
						break
					}
				}
				tot += res
				grid[i][j] = byte('.')
			}
		}
	}
	// fmt.Printf("spaces: %d,robots: %d\n", spc, ct)
	return tot
}

type Point struct {
	x int
	y int
}

func makeKey(nums []int) string {
	// 8 bytes per 64-bit integer
	buf := make([]byte, len(nums)*8)
	for i, n := range nums {
		binary.LittleEndian.PutUint64(buf[i*8:], uint64(n))
	}
	return string(buf)
}

func makeConstSlice(pnts []Point) [13]Point {
	for len(pnts) < 13 {
		pnts = append(pnts, Point{})
	}
	return [13]Point(pnts)
}

func eval(robots []Point, dp [][]int) (bool, int) {
	tot := 0
	for _, P := range robots {
		i, j := P.x, P.y
		if i == 0 || j == 0 {
			continue
		}
		// fmt.Printf("%d %d %d\n",i,j, dp[i][j])
		tot = max(tot, dp[i][j])
	}
	return tot == 0, tot
}

func Part1(input string) {
	// Implement the solution for day 10 part 1 here
	fmt.Println("Part 1 solution for day 10")
	mazes := strings.Split(input, "\n\n")
	p := 1
	for _, maze := range mazes {
		m := solveMaze(maze)
		// fmt.Printf("maze %d : %d\n", i, m)
		p *= m
	}
	fmt.Printf("ans: %d\n", p)
}

type astarNode struct {
	robots [13]Point
	n      int // active robot count
	g      int // moves taken so far
	h      int // max distance to nearest shelter across all robots
	f      int // g + h
	pdir   Point
	index  int
}

type astarHeap []*astarNode

func (h astarHeap) Len() int { return len(h) }

func (h astarHeap) Less(i, j int) bool {
	if h[i].f == h[j].f {
		return h[i].h > h[j].h // tie-break toward smaller remaining h
	}
	return h[i].f < h[j].f
}

func (h astarHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *astarHeap) Push(x any) {
	n := len(*h)
	item := x.(*astarNode)
	item.index = n
	*h = append(*h, item)
}

func (h *astarHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*h = old[:n-1]
	return item
}

func getNbors(robots [13]Point, grid [][]byte, pdir Point) ([][]Point, []Point) {
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	nbors := make([][]Point, 0)
	for _, dir := range dirs {
		// if pdir == (Point{-dir.x, -dir.y}) {
		// 	continue
		// }
		nrobots := make([]Point, len(robots))
		for i, robot := range robots {
			nrobots[i] = robots[i]
			nrobot := Point{robot.x + dir.x, robot.y + dir.y}
			if nrobot.x < 0 || nrobot.y < 0 || nrobot.x >= len(grid) || nrobot.y >= len(grid[0]) {
				continue
			}
			if grid[nrobot.x][nrobot.y] == byte('#') {
				continue
			}
			nrobots[i] = nrobot
		}
		nbors = append(nbors, nrobots)
	}
	return nbors, dirs
}

func help(grid [][]byte, shelters map[Point]int) [][]int {
	dp := make([][]int, 0)
	for range len(grid) {
		rdp := make([]int, 0)
		for range len(grid[0]) {
			rdp = append(rdp, int(1e9))
		}
		dp = append(dp, rdp)
	}
	for P := range shelters {
		i, j := P.x, P.y
		Q := make([][]int, 0)
		Q = append(Q, []int{i, j, 0})
		dirs := [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
		dp[i][j] = 0
		for k := 0; k < len(Q); k++ {
			ii, jj, dd := Q[k][0], Q[k][1], Q[k][2]
			for _, dir := range dirs {
				i2, j2 := ii+dir[0], jj+dir[1]
				if i2 < 0 || j2 < 0 || i2 >= len(grid) || j2 >= len(grid[0]) {
					continue
				}
				if grid[i2][j2] == byte('#') {
					continue
				}
				if dp[i2][j2] <= dd+1 {
					continue
				}
				dp[i2][j2] = dd + 1
				Q = append(Q, []int{i2, j2, dd + 1})
			}
		}
	}
	return dp
}

func solveMaze2(maze string) int {
	PQ := &astarHeap{}
	heap.Init(PQ)
	grid := make([][]byte, 0)
	rows := strings.Split(maze, "\n")
	for _, row := range rows {
		grid = append(grid, []byte(row))
	}
	shelters := make(map[Point]int)
	robots := []Point{}
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == byte('S') {
				shelters[Point{i, j}] = 1
			} else if grid[i][j] == '@' {
				robots = append(robots, Point{i, j})
			}
		}
	}
	dp := help(grid, shelters)
	// for _, rdp := range dp {
	// 	for _, x := range rdp {
	// 		fmt.Printf("%d ", x)
	// 	}
	// 	fmt.Print("\n")
	// }
	fg, h0 := eval(robots, dp)
	if fg {
		return 0
	}
	bestG := make(map[[13]Point]int)
	initKey := makeConstSlice(robots)
	bestG[initKey] = 0
	heap.Push(PQ, &astarNode{
		robots: initKey,
		n:      len(robots),
		g:      0,
		h:      h0,
		f:      h0,
		pdir:   Point{-1, -1},
	})
	best := int(1e9)
	for !(PQ.Len() == 0) {
		conf := heap.Pop(PQ).(*astarNode)
		if pG, exists := bestG[conf.robots]; exists && pG < conf.g {
			continue
		}
		if conf.h == 0 {
			return conf.g
		}
		if conf.f >= best {
		// fmt.Printf("%d %d %d\n",conf.g, best, conf.f)
			break
		}
		nextG := conf.g + 1
		nbors, dirs := getNbors(conf.robots, grid, conf.pdir)
		for i, nbor := range nbors {
			nKey := makeConstSlice(nbor)
			if pNG, exists := bestG[nKey]; exists && pNG <= nextG {
				continue
			}
			_, nh := eval(nbor, dp)
			bestG[nKey] = nextG
			heap.Push(PQ, &astarNode{
				robots: nKey,
				n:      len(robots),
				g:      nextG,
				h:      nh,
				f:      nextG + nh,
				pdir:   dirs[i],
			})
		}
	}
	return best
}

func Part2(input string) {
	// Implement the solution for day 10 part 2 here
	fmt.Println("Part 2 solution for day 10")
	mazes := strings.Split(input, "\n\n")
	p := 1
	for i, maze := range mazes {
		m := solveMaze2(maze)
		fmt.Printf("maze %d : %d\n", i, m)
		p *= m
	}
	fmt.Printf("ans: %d\n", p)
}