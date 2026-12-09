package day9

import (
	"fmt"
	"os"
	"strings"
)

func parseInfo(line string) []byte {
	return []byte(line)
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

type Point struct {
	x int
	y int
}

func status(p Point, dir Point, bounds Point, grid [][]byte) int {
	neighbor := Point{p.x + dir.x, p.y + dir.y}
	if neighbor.x < 0 || neighbor.x >= bounds.x || neighbor.y < 0 || neighbor.y >= bounds.y {
		return -1
	}
	if grid[neighbor.x][neighbor.y] == byte('.') {
		return 0
	}
	if grid[neighbor.x][neighbor.y] == byte('#') {
		return -1
	}
	if dir.x == 1 {
		if grid[neighbor.x][neighbor.y] == byte('|') ||
			grid[neighbor.x][neighbor.y] == byte('J') ||
			grid[neighbor.x][neighbor.y] == byte('L') {
			return 1
		}
		return -1
	} else if dir.y == 1 {
		if grid[neighbor.x][neighbor.y] == byte('-') ||
			grid[neighbor.x][neighbor.y] == byte('J') ||
			grid[neighbor.x][neighbor.y] == byte('7') {
			return 1
		}
		return -1
	} else if dir.x == -1 {
		if grid[neighbor.x][neighbor.y] == byte('|') ||
			grid[neighbor.x][neighbor.y] == byte('F') ||
			grid[neighbor.x][neighbor.y] == byte('7') {
			return 1
		}
		return -1
	} else {
		if grid[neighbor.x][neighbor.y] == byte('-') ||
			grid[neighbor.x][neighbor.y] == byte('F') ||
			grid[neighbor.x][neighbor.y] == byte('L') {
			return 1
		}
		return -1
	}
}

func helper(dirs []Point) byte {
	if dirs[0].x == 1 {
		if dirs[1].y == 1 {
			return byte('F')
		} else if dirs[1].x == -1 {
			return byte('|')
		} else if dirs[1].y == -1 {
			return byte('7')
		}
		return byte(0)
	} else if dirs[0].y == 1 {
		if dirs[1].x == -1 {
			return byte('L')
		} else if dirs[1].y == -1 {
			return byte('-')
		}
		return byte(0)
	} else if dirs[0].x == -1 {
		if dirs[1].y == -1 {
			return byte('J')
		}
		return byte(0)
	}
	return byte(0)

}

func connects(P Point, dir Point, b byte) bool {
	if dir.x == 1 {
		if b == byte('|') || b == byte('J') || b == 'L' {
			return true
		}
	} else if dir.y == 1 {
		if b == byte('-') || b == byte('J') || b == '7' {
			return true
		}
	} else if dir.x == -1 {
		if b == byte('|') || b == byte('F') || b == '7' {
			return true
		}
	} else if dir.y == -1 {
		if b == byte('-') || b == byte('F') || b == 'L' {
			return true
		}
	}
	return false
}

func isValid(P Point, bounds Point, Odirs []Point, grid [][]byte) bool {
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for _, dir := range dirs {
		neighbor := Point{P.x + dir.x, P.y + dir.y}
		outbound := neighbor.x < 0 || neighbor.x >= bounds.x || neighbor.y < 0 || neighbor.y >= bounds.y
		if Odirs[0] == dir || Odirs[1] == dir {
			if outbound {
				return false
			}
			if grid[neighbor.x][neighbor.y] == byte('#') {
				return false
			}
			if grid[neighbor.x][neighbor.y] == byte('.') {
				continue
			}
			if connects(neighbor, dir, grid[neighbor.x][neighbor.y]) {
				continue
			}
			return false
		} else {
			if outbound {
				continue
			}
			if grid[neighbor.x][neighbor.y] == byte('.') || grid[neighbor.x][neighbor.y] == byte('#') {
				continue
			}
			if !connects(neighbor, dir, grid[neighbor.x][neighbor.y]) {
				continue
			}
			return false
		}
	}
	return true
}
func change(P Point, grid [][]byte) (bool, byte) {
	n, m := len(grid), len(grid[0])
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	stats := []Point{}
	o, z, no := 0, 0, 0
	for i, dir := range dirs {
		stat := status(P, dir, Point{n, m}, grid)
		stats = append(stats, Point{i, stat})
		switch stat {
		case 1:
			o++
		case -1:
			no++
		default:
			z++
		}
	}
	if no > 2 || o > 2 {
		return false, byte(0)
	}
	if o == 2 {
		test := []Point{}
		for i, dir := range dirs {
			if stats[i].y == 1 {
				test = append(test, dir)
			}
		}
		// fmt.Printf("Dir 0: %d %d , Dir 1: %d %d\n", test[0].x, test[0].y, test[1].x, test[1].y)
		return true, helper(test)
	} else if no == 2 {
		test := []Point{}
		for i, dir := range dirs {
			if stats[i].y != -1 {
				test = append(test, dir)
			}
		}
		// fmt.Printf("Dir 0: %d %d , Dir 1: %d %d\n", test[0].x, test[0].y, test[1].x, test[1].y)
		return true, helper(test)
	}
	return false, byte(0)
}

type changes struct {
	i  int
	j  int
	ch byte
}

type DSU struct {
	par  []int
	rank []int
}

func (ds *DSU) set(n int) {
	// fmt.Printf("%d %d\n",len(ds.par), len(ds.rank))
	for i := range n {
		ds.par = append(ds.par, i)
		ds.rank = append(ds.rank, 1)
	}
	// fmt.Printf("%d %d\n",len(ds.par), len(ds.rank))
}

func (ds *DSU) find(u int) int {
	if ds.par[u] != u {
		ds.par[u] = ds.find(ds.par[u])
	}
	return ds.par[u]
}

func (ds *DSU) comb(u, v int) bool {
	ru, rv := ds.find(u), ds.find(v)
	if ru != rv {
		if ds.rank[ru] >= ds.rank[rv] {
			ds.par[rv] = ru
			ds.rank[ru] += ds.rank[rv]
		} else {
			ds.par[ru] = rv
			ds.rank[rv] += ds.rank[ru]
		}
		return true
	}
	return false
}
func remap(grid [][]byte) map[Point]int {
	vis := make([][]bool, 0)
	for i := range len(grid) {
		rvis := make([]bool, 0)
		for j := range len(grid[0]) {
			rvis = append(rvis, grid[i][j] != byte('.'))
		}
		vis = append(vis, rvis)
	}
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	sz := -1
	st := make(map[Point]int)
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if !vis[i][j] {
				Q := make([]Point, 0)
				Q = append(Q, Point{i, j})
				vis[i][j] = true
				mps := make(map[Point]int)
				mps[Point{i, j}] = 1
				for k := 0; k < len(Q); k++ {
					P := Q[k]
					for _, dir := range dirs {
						Pn := Point{P.x + dir.x, P.y + dir.y}
						if Pn.x < 0 || Pn.y < 0 || Pn.x >= len(grid) || Pn.y >= len(grid[0]) {
							continue
						}
						if vis[Pn.x][Pn.y] {
							continue
						}
						vis[Pn.x][Pn.y] = true
						mps[Pn] = 1
						Q = append(Q, Pn)
					}
				}
				if sz == -1 || len(mps) < len(st) {
					st = mps
					sz = len(mps)
				}
			}
		}
	}
	return st
}
func dfs(grid [][]byte, mpp map[Point]int, bst *int) bool {
	left := 0
	Changes := []changes{}
	for {
		fg := false
		left = 0
		for i := range len(grid) {
			for j := range len(grid[i]) {
				if grid[i][j] != byte('.') {
					continue
				}
				ok, ch := change(Point{i, j}, grid)
				if ok {
					// fmt.Printf("Point: %d %d %v\n", i,j, ch)
					fg = true
					grid[i][j] = ch
					Changes = append(Changes, changes{i, j, ch})
				} else {
					left++
				}
			}
		}
		if !fg {
			break
		}
	}
	// if left == 0 {
	// 	return true
	// }
	// fmt.Printf("Left: %d\n", left)
	dirs := []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	Odirs := make([][]Point, 0)
	for i := range 4 {
		for j := range 4 {
			if j > i {
				Odirs = append(Odirs, []Point{dirs[i], dirs[j]})
			}
		}
	}
	chs := []byte{byte('F'), byte('|'), byte('7'), byte('L'), byte('-'), byte('J')}
	ds := DSU{}
	ds.set(len(grid) * len(grid[0]))
	prune := false
	snaked := false
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] == byte('.') || grid[i][j] == byte('#') {
				continue
			}
			for k, cc := range chs {
				if cc == grid[i][j] {
					for _, dr := range Odirs[k] {
						if dr.x < 0 || dr.y < 0 {
							continue
						}
						neighbor := Point{i + dr.x, j + dr.y}
						// if neighbor.x < 0 || neighbor.y < 0 || neighbor.x >= len(grid) || neighbor.y >= len(grid[0]) {
						// for _, row := range grid {
						// 	for _, chc := range row {
						// 		fmt.Printf("%c", chc)
						// 	}
						// 	fmt.Print("\n")
						// }
						// }
						if grid[neighbor.x][neighbor.y] == byte('.') || grid[neighbor.x][neighbor.y] == byte('#') {
							continue
						}
						if !ds.comb(i+j*len(grid), neighbor.x+len(grid)*neighbor.y) {
							// fmt.Printf("%d %d %d %d\n", i,j, neighbor.x, neighbor.y)
							// for _, row := range grid {
							// 	for _, chc := range row {
							// 		fmt.Printf("%c", chc)
							// 	}
							// 	fmt.Print("\n")
							// }
							if !snaked {
								snaked = true
								continue
							}
							prune = true
							break
						}
					}
					break
				}
			}
			if prune {
				break
			}
		}
		if prune {
			break
		}
	}
	if prune {
		for _, chng := range Changes {
			grid[chng.i][chng.j] = byte('.')
		}
		return false
	}
	if snaked && left == 0 {
		return true
	}
	if snaked {
		for _, chng := range Changes {
			grid[chng.i][chng.j] = byte('.')
		}
		return false
	}
	if left <= *bst {
		*bst = left
		output := ""
		for i := range len(grid) {
			srow := ""
			for _, x := range grid[i] {
				srow += string(x)
			}
			output += srow + "\n"
		}
		os.WriteFile("helpers/day9_p2.txt", []byte(output), os.ModeAppend)
	}
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] != byte('.') {
				continue
			}
			P := Point{i, j}
			okv := false
			for _, Odir := range Odirs {
				if isValid(P, Point{len(grid), len(grid[i])}, Odir, grid) {
					okv = true
					break
				}
			}
			if okv {
				continue
			}
			for _, chng := range Changes {
				grid[chng.i][chng.j] = byte('.')
			}
			return false
		}
	}
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] != byte('.') {
				continue
			}
			if mpp[Point{i, j}] == 0 {
				continue
			}
			P := Point{i, j}
			for k, Odir := range Odirs {
				if isValid(P, Point{len(grid), len(grid[i])}, Odir, grid) {
					grid[i][j] = chs[k]
					if dfs(grid, mpp, bst) {
						return true
					} else {
						grid[i][j] = byte('.')
					}
				}
			}
			for _, chng := range Changes {
				grid[chng.i][chng.j] = byte('.')
			}
			return false
		}
	}
	mpp = remap(grid)
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] != byte('.') {
				continue
			}
			if mpp[Point{i, j}] == 0 {
				continue
			}
			P := Point{i, j}
			for k, Odir := range Odirs {
				if isValid(P, Point{len(grid), len(grid[i])}, Odir, grid) {
					grid[i][j] = chs[k]
					if dfs(grid, mpp, bst) {
						return true
					} else {
						grid[i][j] = byte('.')
					}
				}
			}
			for _, chng := range Changes {
				grid[chng.i][chng.j] = byte('.')
			}
			return false
		}
	}
	for _, chng := range Changes {
		grid[chng.i][chng.j] = byte('.')
	}
	return false
}

func Part1(input string) {
	// Implement the solution for day 9 part 1 here
	fmt.Println("Part 1 solution for day 9")
	grid := parseLines(input, parseInfo)
	for range len(grid) {
		fg := false
		for i := range len(grid) {
			for j := range len(grid[i]) {
				if grid[i][j] != byte('.') {
					continue
				}
				ok, ch := change(Point{i, j}, grid)
				if ok {
					// fmt.Printf("Point: %d %d %v\n", i,j, ch)
					fg = true
					grid[i][j] = ch
				}
			}
		}
		if !fg {
			break
		}
	}
	mp := make(map[byte]int)
	mp[byte('|')] = 2
	mp[byte('-')] = 3
	mp[byte('F')] = 5
	mp[byte('7')] = 7
	mp[byte('L')] = 11
	mp[byte('J')] = 13
	total := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			costmul := 1 + i + j*1000
			total += costmul * mp[grid[i][j]]
		}
	}
	output := ""
	for i := range len(grid) {
		srow := ""
		for _, x := range grid[i] {
			srow += string(x)
		}
		output += srow + "\n"
	}
	os.WriteFile("helpers/day9.txt", []byte(output), os.ModeAppend)
	fmt.Printf("ans: %d\n", total)
}

func Part2(input string) {
	// Implement the solution for day 9 part 2 here
	fmt.Println("Part 2 solution for day 9")
	grid := parseLines(input, parseInfo)
	bst := 1000000
	dfs(grid, map[Point]int{}, &bst)
	mp := make(map[byte]int)
	mp[byte('|')] = 2
	mp[byte('-')] = 3
	mp[byte('F')] = 5
	mp[byte('7')] = 7
	mp[byte('L')] = 11
	mp[byte('J')] = 13
	total := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			costmul := 1 + i + j*1000
			total += costmul * mp[grid[i][j]]
		}
	}
	output := ""
	for i := range len(grid) {
		srow := ""
		for _, x := range grid[i] {
			srow += string(x)
		}
		output += srow + "\n"
	}
	os.WriteFile("helpers/day9_p2.txt", []byte(output), os.ModeAppend)
	fmt.Printf("ans: %d\n", total)
}
