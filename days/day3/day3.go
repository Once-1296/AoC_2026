package day3

import (
	"fmt"
	"strings"
)

func Part1(input string) {
	// Implement the solution for day 3 part 1 here
	fmt.Println("Part 1 solution for day 3")
	grid := make([][]rune, 0)
	for line := range strings.Lines(input) {
		row := line
		if line[len(line)-1] == '\n' {
			row = row[:len(line)-1]
		}
		grid = append(grid, []rune(row))
	}
	fmt.Printf("%d x %d grid\n", len(grid), len(grid[0]))
	tot := 0
	for i := range len(grid) {
		for j := range len(grid) {
			if grid[i][j] != '#' {
				continue
			}
			for k := range len(grid) {
				if k == 0 {
					continue
				}
				x, y := i+k, j+k
				if x >= len(grid) || y >= len(grid) {
					continue
				}
				if grid[i][y] == '#' && grid[x][j] == '#' && grid[x][y] == '#' {
					tot += 1
				}
			}
		}
	}
	fmt.Printf("ans: %d\n", tot)

}

type Point struct {
	x int
	y int
}
type Side struct {
	mx int
	my int
}

func manh(P1, P2 Point) Side {
	return Side{mx: max(P1.x-P2.x, P2.x-P1.x), my: max(P1.y-P2.y, P2.y-P1.y)}
}

func check(square []Point) bool {
	s1 := manh(square[0], square[1])
	s2 := manh(square[2], square[1])
	s3 := manh(square[2], square[3])
	s4 := manh(square[0], square[3])
	s5 := manh(square[0], square[2])
	s6 := manh(square[3], square[1])
	var sides []Side
	sides = append(sides, s1)
	sides = append(sides, s2)
	sides = append(sides, s3)
	sides = append(sides, s4)
	sides = append(sides, s5)
	sides = append(sides, s6)
	for i := range 6 {
		for j := range 6 {
			if j <= i {
				continue
			}
			if sides[i].mx+sides[i].my > sides[j].mx+sides[j].my {
				tmp := sides[j]
				sides[j] = sides[i]
				sides[i] = tmp
			} else if sides[i].mx+sides[i].my == sides[j].mx+sides[j].my && sides[i].mx > sides[j].my {
				tmp := sides[j]
				sides[j] = sides[i]
				sides[i] = tmp
			}
		}
	}
	if sides[5].mx+sides[5].my != sides[4].mx+sides[4].my {
		return false
	}
	for i := range 4 {
		if sides[0].mx+sides[0].my != sides[i].mx+sides[i].my {
			return false
		}
	}
	if sides[5].mx+sides[5].my == sides[3].mx+sides[3].my {
		return false
	}
	if sides[5].mx != sides[4].my || sides[5].my != sides[4].mx {
		return false
	}
	if sides[0] != sides[1] || sides[2] != sides[3] {
		return false
	}
	if sides[2].mx != sides[1].my || sides[2].my != sides[1].mx {
		return false
	}
	return true
}

func Part2(input string) {
	// Implement the solution for day 3 part 2 here
	fmt.Println("Part 2 solution for day 3")
	grid := make([][]rune, 0)
	for line := range strings.Lines(input) {
		row := line
		if line[len(line)-1] == '\n' {
			row = row[:len(line)-1]
		}
		grid = append(grid, []rune(row))
	}
	fmt.Printf("%d x %d grid\n", len(grid), len(grid[0]))
	// var pnts []Point
	tot := 0
	n := len(grid)
	for i := range len(grid) {
		for j := range len(grid) {
			if grid[i][j] != '#' {
				continue
			}
			// pnts = append(pnts, Point{x: i, y:j})
			for k := -len(grid); ; k++ {
				if i+k >= len(grid) {
					break
				}
				if i+k < 0 {
					continue
				}
				for ll := -len(grid); ; ll++ {
					if j+ll >= len(grid) {
						break
					}
					if j+ll < 0 {
						continue
					}
					if k == 0 && ll == 0 {
						continue
					}
					// if i == 0 && j == 4 && k == 4 {
					// 	fmt.Printf("%d\n", ll)
					// }
					i1, j1 := i+k, j+ll
					i2, j2 := i1 - ll, j1 + k
					if i2 < 0 || i2 >= n || j2 < 0 || j2 >= n {

					} else {
						i3, j3 := i2-k, j2-ll
						if i3 < 0 || i3 >= n || j3 < 0 || j3 >= n {

						} else {
							if  grid[i1][j1] == '#' && grid[i2][j2] == '#' && grid[i3][j3] == '#' {
								tot += 1
							}
						}

					}
					i2 , j2 = i1+ ll, j1 - k
					// if i == 0 && j == 4 && k == 4  && ll == 2{
					// 	fmt.Printf("%d %d %d %d\n",i1, j1, i2, j2)
					// }
					if i2 < 0 || i2 >= n || j2 < 0 || j2 >= n {

					} else {
						i3, j3 := i2-k, j2-ll
						if i3 < 0 || i3 >= n || j3 < 0 || j3 >= n {

						} else {
							if  grid[i1][j1] == '#' && grid[i2][j2] == '#' && grid[i3][j3] == '#' {
								tot += 1
							}
						}

					}
				}
			}
		}
	}
	// ln := len(pnts)
	// fmt.Printf("%d points\n", ln)
	// for i := range ln {
	// 	for j := range ln {
	// 		if j <= i {
	// 			continue
	// 		}
	// 		p1, p2 := pnts[i] , pnts[j]
	// 		side := manh(p1, p2)
	// 		for k1 := range 2 {
	// 			for k2 := range 2 {

	// 			}
	// 		}
	// 	}
	// }
	fmt.Printf("ans: %d\n", tot/8)
}
