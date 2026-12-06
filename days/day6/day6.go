package day6

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func Part1(input string) {
	// Implement the solution for day 6 part 1 here
	fmt.Println("Part 1 solution for day 6")
	lines := strings.Split(input, "\n")
	mp := make(map[int][]int)
	for i := range lines {
		line := lines[i]
		parts := strings.Split(line, "-")
		part1, part2 := parts[0], parts[1]
		u, _ := strconv.Atoi(part1)
		vs := strings.Split(part2, ",")
		for j := range vs {
			v, _ := strconv.Atoi(vs[j])
			mp[u] = append(mp[u], v)
			mp[v] = append(mp[v], u)
		}
	}
	n2 := len(mp)
	n := int(math.Sqrt(float64(n2)))
	corners := make([]int, 0)
	for i := range n2 {
		if len(mp[i]) == 2 {
			corners = append(corners, i)
		}
	}
	dist := make(map[int]int)
	par := make(map[int]int)
	for k := range mp {
		// fmt.Printf("%d ",k)
		dist[k] = 1000000
		par[k] = -1
	}
	q := make([]int, 0)
	q = append(q, corners[0])
	dist[corners[0]] = 0
	for i := 0; i < len(q); i++ {
		// fmt.Printf("%d\n",i)
		u := q[i]
		for vi := range mp[u] {
			v := mp[u][vi]
			if dist[v] == 1000000 {
				dist[v] = dist[u] + 1
				par[v] = u
				q = append(q, v)
			}
		}
	}
	// for ci := range corners {
	// 	fmt.Printf("%d\n", corners[ci])
	// }
	c2 := corners[2]
	if dist[corners[1]] == n-1 {
		c2 = corners[1]
	}
	grid := make([][]int, 0)
	row := make([]int, 0)
	seen := make(map[int]int)
	for i := c2; i != -1; {
		// fmt.Printf("%d ",i)
		seen[i] = 1
		row = append(row, i)
		i = par[i]
	}
	// fmt.Print("\n")

	grid = append(grid, row)
	for range n - 1 {
		nrow := make([]int, 0)
		for i := range n {
			u := row[i]
			for vi := range mp[u] {
				v := mp[u][vi]
				if seen[v] == 0 {
					nrow = append(nrow, v)
					seen[v] = 1
					break
				}
			}
		}
		// for ri := range nrow {
		// 	fmt.Printf("%d ",nrow[ri])
		// }
		// fmt.Print("\n")
		grid = append(grid, nrow)
		row = nrow
	}
	output := ""
	for i := range n {
		srow := ""
		for _, x := range grid[i] {
			srow += strconv.Itoa(x) + " "
		}
		output += srow + "\n"
	}
	outfile := fmt.Sprint("helpers/day6.txt")
	os.WriteFile(outfile, []byte(output), os.ModeAppend)
	fmt.Printf("ans: %d\n", grid[n/2][n/2])
}

type Point struct {
	x int
	y int
}

func flipH(grid [][]int) [][]int {
	for ro := range grid {
		for l, r := 0, len(grid[ro])-1; l < r; {
			tmp := grid[ro][l]
			grid[ro][l] = grid[ro][r]
			grid[ro][r] = tmp
			l++
			r--
		}
	}
	return grid
}

func flipV(grid [][]int) [][]int {
	for co := range grid {
		for l, r := 0, len(grid)-1; l < r; {
			tmp := grid[l][co]
			grid[l][co] = grid[r][co]
			grid[r][co] = tmp
			l++
			r--
		}
	}
	return grid
}

func rotate(grid [][]int) [][]int {
	n := len(grid)
	for i := 0; 2*i < n; i++ {
		for j := i; j < n-1-i; j++ {
			tmp := grid[i][j]
			pos := j - i
			ln := n - 1 - 2*i
			grid[i][j] = grid[i+pos][i+ln]
			grid[i+pos][i+ln] = grid[i+ln][i+ln-pos]
			grid[i+ln][i+ln-pos] = grid[i+ln-pos][i]
			grid[i+ln-pos][i] = tmp
		}
	}
	return grid
}

func eval(grid [][]int, P1, P2, P3 Point) (bool, Point) {
	cmap := make(map[int]Point)
	n := len(grid)
	for i := range n {
		for j := range n {
			cmap[grid[i][j]] = Point{i, j}
		}
	}
	cx, cy := P1.x-cmap[1].x, P1.y-cmap[1].y
	x2, y2 := cmap[2].x+cx, cmap[2].y+cy
	x3, y3 := cmap[3].x+cx, cmap[3].y+cy
	fmt.Printf("x1: %d, y1: %d, x2: %d, y2: %d, x3: %d, y3: %d\n", cmap[1].x, cmap[1].y, cmap[2].x, cmap[2].y, cmap[3].x, cmap[3].y)
	fmt.Printf("cx: %d, cy: %d, x2: %d, y2: %d, x3: %d, y3: %d\n", cx, cy, x2, y2, x3, y3)
	if x2 == P2.x && y2 == P2.y && x3 == P3.x && y3 == P3.y {
		return true, Point{cmap[2026].x + cx, cmap[2026].y + cy}
	}
	return false, Point{}
}

func Part2(input string) {
	// Implement the solution for day 6 part 2 here
	fmt.Println("Part 2 solution for day 6")
	lines := strings.Split(input, "\n")
	mp := make(map[int][]int)
	for i := range lines {
		line := lines[i]
		parts := strings.Split(line, "-")
		part1, part2 := parts[0], parts[1]
		u, _ := strconv.Atoi(part1)
		vs := strings.Split(part2, ",")
		for j := range vs {
			v, _ := strconv.Atoi(vs[j])
			mp[u] = append(mp[u], v)
			mp[v] = append(mp[v], u)
		}
	}
	n2 := len(mp)
	n := int(math.Sqrt(float64(n2)))
	corners := make([]int, 0)
	for i := range n2 {
		if len(mp[i]) == 2 {
			corners = append(corners, i)
		}
	}
	dist := make(map[int]int)
	par := make(map[int]int)
	for k := range mp {
		// fmt.Printf("%d ",k)
		dist[k] = 1000000
		par[k] = -1
	}
	q := make([]int, 0)
	q = append(q, corners[0])
	dist[corners[0]] = 0
	for i := 0; i < len(q); i++ {
		// fmt.Printf("%d\n",i)
		u := q[i]
		for vi := range mp[u] {
			v := mp[u][vi]
			if dist[v] == 1000000 {
				dist[v] = dist[u] + 1
				par[v] = u
				q = append(q, v)
			}
		}
	}
	// for ci := range corners {
	// 	fmt.Printf("%d\n", corners[ci])
	// }
	c2 := corners[2]
	if dist[corners[1]] == n-1 {
		c2 = corners[1]
	}
	grid := make([][]int, 0)
	row := make([]int, 0)
	seen := make(map[int]int)
	for i := c2; i != -1; {
		// fmt.Printf("%d ",i)
		seen[i] = 1
		row = append(row, i)
		i = par[i]
	}
	// fmt.Print("\n")

	grid = append(grid, row)
	for range n - 1 {
		nrow := make([]int, 0)
		for i := range n {
			u := row[i]
			for vi := range mp[u] {
				v := mp[u][vi]
				if seen[v] == 0 {
					nrow = append(nrow, v)
					seen[v] = 1
					break
				}
			}
		}
		// for ri := range nrow {
		// fmt.Printf("%d ",nrow[ri])
		// }
		// fmt.Print("\n")
		grid = append(grid, nrow)
		row = nrow
	}
	// fmt.Printf("ans: %d\n", grid[n/2][n/2])
	p1, p2, p3 := Point{47, 30}, Point{29, 59}, Point{56, 35}
	// p1, p2, p3 := Point{11, 20}, Point{10, 22}, Point{12, 20}
	for i := range 4 {
		fmt.Printf("%d\n", grid[13][36])
		if (i & 1) != 0 {
			grid = flipH(grid)
		}
		if (i & 2) != 0 {
			grid = flipV(grid)
		}
		for range 4 {
		fg, P2026 := eval(grid, p1, p2, p3)
		if fg {
			fmt.Printf("ans: %d %d\n", P2026.x, P2026.y)
		}
		grid = rotate(grid)
		}
		if (i & 2) != 0 {
			grid = flipV(grid)
		}
		if (i & 1) != 0 {
			grid = flipH(grid)
		}

		fmt.Print("\n")
	}
}
