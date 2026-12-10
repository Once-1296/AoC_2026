package day10

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/shellfly/algo/algs4"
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

func eval(grid [][]byte, robots []Point, shelters map[Point]int, G int) (bool, int) {
	tot := 0
	ct := 0
	for _, P := range robots {
		i, j := P.x, P.y
		ct++
		if shelters[P] != 0 {
			continue
		}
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
				if shelters[Point{i2, j2}] != 0 {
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
		tot = max(tot, res)
	}
	return tot == 0, G + tot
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

type QueueItem struct {
	score  int
	g      int
	robots []Point
	pdir   Point
}

func (q QueueItem) String() string {
	return fmt.Sprintf("score: %d\n", q.score)
}

func (q QueueItem) CompareTo(other interface{}) int {
	// Type-assert 'other' back to QueueItem
	o, ok := other.(QueueItem)
	if !ok {
		// Handle unexpected types (or panic depending on library expectations)
		return 0
	}
	// Compare by score
	return cmp.Compare(q.score, o.score)
}

func getNbors(robots []Point, grid [][]byte, pdir Point) ([][]Point, []Point) {
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	nbors := make([][]Point, 0)
	for _, dir := range dirs {
		if pdir == dir {
			continue
		}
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

func help(grid [][]byte, robots []Point, shelters map[Point]int) []int {
	tot := []int{}
	for _, P := range robots {
		i, j := P.x, P.y
		if shelters[P] != 0 {
			continue
		}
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
				if shelters[Point{i2, j2}] != 0 {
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
		tot = append(tot, res)
	}
	return tot
}

func solveMaze2(maze string) int {
	PQ := algs4.NewMinPQ()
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
	fg, sc := eval(grid, robots, shelters, 0)
	// fmt.Printf("initial score: %f\n", sc)
	if fg {
		return 0
	}
	openlist := make(map[[13]Point]int)
	closed := make(map[[13]Point]int)
	PQ.Insert(QueueItem{sc, 0, robots, Point{-1, -1}})
	_, init := eval(grid, robots, shelters, 0)
	openlist[makeConstSlice(robots)] = init
	best := 10000000
	for !PQ.IsEmpty() {
		tp := PQ.DelMin()
		conf, ok := tp.(QueueItem)
		if !ok {
			continue
		}
		scr := conf.score
		if scr > openlist[makeConstSlice(conf.robots)] {
			continue
		}
		if conf.score == conf.g {
			best = conf.score
			break
		}
		delete(openlist, makeConstSlice(conf.robots))
		closed[makeConstSlice(conf.robots)] = 1
		// fmt.Printf("score: %d\n", scr)
		// hp := help(grid, conf.robots, shelters)
		// for xi, x:= range hp {
		// 	fmt.Printf("robot %d : %d, ", xi,x)
		// }
		// fmt.Printf("G: %d\n", conf.g)
		if scr >= best {
			break
		}
		nbors, dirs := getNbors(conf.robots, grid, conf.pdir)
		for i, nbor := range nbors {
			// if mp[makeConstSlice(nbor)] != 0{
			// 	continue
			// }
			if closed[makeConstSlice(nbor)] != 0 {
				continue
			}
			_, nscr := eval(grid, nbor, shelters, conf.g+1)
			if openlist[makeConstSlice(nbor)] == 0 {
				openlist[makeConstSlice(nbor)] = nscr
				PQ.Insert(QueueItem{nscr, conf.g + 1, nbor, dirs[i]})
			} else if nscr >= openlist[makeConstSlice(nbor)] {
				continue
			} else {
				openlist[makeConstSlice(nbor)] = nscr
				PQ.Insert(QueueItem{nscr, conf.g + 1, nbor, dirs[i]})
			}
		}
	}
	return int(best)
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
