package day10alt

import (
	"container/heap"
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

type Point struct {
	x int
	y int
}

type astarNode struct {
	robots [13]Point
	n      int // active robot count
	g      int // moves taken so far
	h      int // max distance to nearest shelter across all robots
	f      int // g + h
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

func computeShelterDist(grid [][]byte, shelters []Point) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	const inf = int(1e9)

	dist := make([][]int, rows)
	for i := range rows {
		dist[i] = make([]int, cols)
		for j := range cols {
			dist[i][j] = inf
		}
	}

	queue := make([]Point, 0, rows*cols)
	for _, s := range shelters {
		if s.x >= 0 && s.x < rows && s.y >= 0 && s.y < cols && dist[s.x][s.y] != 0 {
			dist[s.x][s.y] = 0
			queue = append(queue, s)
		}
	}

	dirs := [4]Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		d := dist[cur.x][cur.y]
		for _, dir := range dirs {
			nx, ny := cur.x+dir.x, cur.y+dir.y
			if nx < 0 || ny < 0 || nx >= rows || ny >= cols {
				continue
			}
			if grid[nx][ny] == '#' {
				continue
			}
			if dist[nx][ny] != inf {
				continue
			}
			dist[nx][ny] = d + 1
			queue = append(queue, Point{nx, ny})
		}
	}

	return dist
}

func maxShelterHeuristic(robots [13]Point, n int, dist [][]int) int {
	maxH := 0
	for i := range n {
		p := robots[i]
		if dist[p.x][p.y] > maxH {
			maxH = dist[p.x][p.y]
		}
	}
	return maxH
}

func solveMaze2(maze string) int {
	rows := strings.Split(strings.TrimRight(maze, "\r\n"), "\n")
	if len(rows) == 0 {
		return 0
	}

	grid := make([][]byte, len(rows))
	var shelters []Point
	var initRobots [13]Point
	robotCount := 0

	for i, row := range rows {
		grid[i] = []byte(row)
		for j := range len(grid[i]) {
			switch grid[i][j] {
			case 'S':
				shelters = append(shelters, Point{i, j})
			case '@':
				if robotCount < 13 {
					initRobots[robotCount] = Point{i, j}
					robotCount++
				}
			}
		}
	}

	if robotCount == 0 || len(shelters) == 0 {
		return 0
	}

	dist := computeShelterDist(grid, shelters)
	h0 := maxShelterHeuristic(initRobots, robotCount, dist)
	if h0 == 0 {
		return 0
	}

	pq := &astarHeap{}
	heap.Init(pq)

	bestG := make(map[[13]Point]int)
	bestG[initRobots] = 0

	heap.Push(pq, &astarNode{
		robots: initRobots,
		n:      robotCount,
		g:      0,
		h:      h0,
		f:      h0,
	})

	dirs := [4]Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*astarNode)

		// Skip stale entries if a strictly better g was already found for this state.
		if prevG, ok := bestG[cur.robots]; ok && cur.g > prevG {
			continue
		}

		// Goal reached when every robot has 0 distance to a shelter.
		if cur.h == 0 {
			return cur.g
		}

		nextG := cur.g + 1
		for _, dir := range dirs {
			var nextRobots [13]Point
			for i := range cur.n {
				p := cur.robots[i]
				nx, ny := p.x+dir.x, p.y+dir.y
				if nx >= 0 && ny >= 0 && nx < len(grid) && ny < len(grid[nx]) && grid[nx][ny] != '#' {
					nextRobots[i] = Point{nx, ny}
				} else {
					nextRobots[i] = p
				}
			}

			if prevG, ok := nextRobotsImproved(bestG, nextRobots, nextG); !ok {
				_ = prevG
				continue
			}
			bestG[nextRobots] = nextG

			nh := maxShelterHeuristic(nextRobots, cur.n, dist)
			heap.Push(pq, &astarNode{
				robots: nextRobots,
				n:      cur.n,
				g:      nextG,
				h:      nh,
				f:      nextG + nh,
			})
		}
	}

	return -1
}

func nextRobotsImproved(bestG map[[13]Point]int, state [13]Point, nextG int) (int, bool) {
	prevG, seen := bestG[state]
	if !seen || nextG < prevG {
		return prevG, true
	}
	return prevG, false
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