package day12

import (
	"fmt"
	"strings"
)

type Room struct {
	alpha        byte
	recursiveMap [][]byte
	mundaneMap   [][]byte
}

func parsePart(part string) (byte, Room) {
	parts := strings.Split(part, "\n\n")
	alpha := byte(parts[0][6])
	mMap, rMap := [][]byte{}, [][]byte{}
	for _, row := range strings.Split(parts[1], "\n") {
		rMap = append(rMap, []byte(row))
	}
	for _, row := range strings.Split(parts[2], "\n") {
		mMap = append(mMap, []byte(row))
	}
	return alpha, Room{alpha, rMap, mMap}
}

func calcNewState(alpha byte, Idir byte, Odir byte, room Room, oldDp map[string]int) (bool, int) {
	if Idir == Odir {
		return false, int(1e16)
	}
	type QueueItem struct {
		i    int
		j    int
		Idir byte
	}
	Q := []QueueItem{}
	vis := make(map[QueueItem]int)
	exiti, exitj := 0, 0
	switch Odir {
	case byte('L'):
		exiti, exitj = -2, -1

	case byte('R'):
		exiti, exitj = -2, len(room.recursiveMap[0])

	case byte('U'):
		exiti, exitj = -1, -2

	case byte('D'):
		exiti, exitj = len(room.recursiveMap), -2

	}
	switch Idir {
	case byte('L'):
		for i := range len(room.recursiveMap) {
			Q = append(Q, QueueItem{i, 0, Idir})
			vis[QueueItem{i, 0, Idir}] = 0
		}

	case byte('R'):
		m := len(room.recursiveMap[0])
		for i := range len(room.recursiveMap) {
			Q = append(Q, QueueItem{i, m - 1, Idir})
			vis[QueueItem{i, m - 1, Idir}] = 0
		}

	case byte('U'):
		for i := range len(room.recursiveMap[0]) {
			Q = append(Q, QueueItem{0, i, Idir})
			vis[QueueItem{0, i, Idir}] = 0
		}

	case byte('D'):
		n := len(room.recursiveMap)
		for i := range len(room.recursiveMap[0]) {
			Q = append(Q, QueueItem{n - 1, i, Idir})
			vis[QueueItem{n - 1, i, Idir}] = 0
		}

	}
	type Dir struct {
		di   int
		dj   int
		Odir byte
	}
	dirs := []Dir{{1, 0, byte('D')}, {-1, 0, byte('U')}, {0, 1, byte('R')}, {0, -1, byte('L')}}
	oppdir := []byte{byte('U'), byte('D'), byte('L'), byte('R')}
	for i := 0; i < len(Q); i++ {
		front := Q[i]
		for j, dir := range dirs {
			if dir.Odir == front.Idir {
				continue
			}
			i1, j1 := front.i, front.j
			i2, j2 := front.i+dir.di, front.j+dir.dj
			dist, exists := oldDp[string([]byte{room.recursiveMap[i1][j1], front.Idir, dir.Odir})]
			if !exists {
				continue
			}
			if i2 == exiti || j2 == exitj {
				return true, vis[Q[i]] + dist
			}
			if i2 < 0 || j2 < 0 || i2 >= len(room.recursiveMap) || j2 >= len(room.recursiveMap[0]) {
				continue
			}
			if _, exists := vis[QueueItem{i2, j2, oppdir[j]}]; exists {
				continue
			}
			vis[QueueItem{i2, j2, oppdir[j]}] = vis[Q[i]] + dist
			Q = append(Q, QueueItem{i2, j2, oppdir[j]})
		}
	}
	return false, int(1e16)
}

func calcMundaneState(Idir, Odir byte, room Room) (bool, int) {
	if Idir == Odir {
		return false, int(1e16)
	}
	type QueueItem struct {
		i int
		j int
	}
	Q := []QueueItem{}
	vis := make(map[QueueItem]int)
	exiti, exitj := 0, 0
	switch Odir {
	case byte('L'):
		exiti, exitj = -2, -1

	case byte('R'):
		exiti, exitj = -2, len(room.mundaneMap[0])

	case byte('U'):
		exiti, exitj = -1, -2

	case byte('D'):
		exiti, exitj = len(room.mundaneMap), -2

	}
	switch Idir {
	case byte('L'):
		for i := range len(room.mundaneMap) {
			if room.mundaneMap[i][0] == byte('#') {
				continue
			}
			Q = append(Q, QueueItem{i, 0})
			vis[QueueItem{i, 0}] = 0
		}

	case byte('R'):
		m := len(room.mundaneMap[0])
		for i := range len(room.mundaneMap) {
			if room.mundaneMap[i][m-1] == byte('#') {
				continue
			}
			Q = append(Q, QueueItem{i, m - 1})
			vis[QueueItem{i, m - 1}] = 0
		}

	case byte('U'):
		for i := range len(room.mundaneMap[0]) {
			if room.mundaneMap[0][i] == byte('#') {
				continue
			}
			Q = append(Q, QueueItem{0, i})
			vis[QueueItem{0, i}] = 0
		}

	case byte('D'):
		n := len(room.mundaneMap)
		for i := range len(room.mundaneMap[0]) {
			if room.mundaneMap[n-1][i] == byte('#') {
				continue
			}
			Q = append(Q, QueueItem{n - 1, i})
			vis[QueueItem{n - 1, i}] = 0
		}

	}
	type Dir struct {
		di int
		dj int
	}
	// fmt.Printf("%v\n", room.alpha)
	dirs := []Dir{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for i := 0; i < len(Q); i++ {
		front := Q[i]
		// fmt.Printf("%d, %d\n", front.i, front.j)
		for _, dir := range dirs {
			i2, j2 := front.i+dir.di, front.j+dir.dj
			dist := 1
			if i2 == exiti || j2 == exitj {
				return true, vis[Q[i]] + dist
			}
			if i2 < 0 || j2 < 0 || i2 >= len(room.mundaneMap) || j2 >= len(room.mundaneMap[0]) {
				continue
			}
			if room.mundaneMap[i2][j2] == byte('#') {
				continue
			}
			if _, exists := vis[QueueItem{i2, j2}]; exists {
				continue
			}
			vis[QueueItem{i2, j2}] = vis[Q[i]] + dist
			Q = append(Q, QueueItem{i2, j2})
		}
	}
	return false, int(1e16)
}

func Part1(input string) {
	// Implement the solution for day 12 part 1 here
	fmt.Println("Part 1 solution for day 12")
	parts := strings.Split(input, "\n\n\n")
	mp := make(map[byte]Room)
	for _, part := range parts {
		alpha, room := parsePart(part)
		mp[alpha] = room
	}
	dirs := []byte{byte('L'), byte('R'), byte('U'), byte('D')}
	initDp := make(map[string]int)
	curDp := initDp
	for alpha, room := range mp {
		for _, Idir := range dirs {
			for _, Odir := range dirs {
				ok, val := calcMundaneState(Idir, Odir, room)
				if ok {
					// fmt.Printf("%v : %d\n", alpha, val)
					curDp[string([]byte{alpha, Idir, Odir})] = val
				}
			}
		}
	}
	iters := 8
	for range iters {
		newDp := make(map[string]int)
		for alpha, room := range mp {
			for _, Idir := range dirs {
				for _, Odir := range dirs {
					ok, val := calcNewState(alpha, Idir, Odir, room, curDp)
					if ok {
						newDp[string([]byte{alpha, Idir, Odir})] = val
					}
				}
			}
		}
		curDp = newDp
	}
	fmt.Printf("ans: %d\n", curDp[string([]byte{byte('T'), byte('L'), byte('R')})]-1)
}

func Part2(input string) {
	fmt.Println("Happy Holidays!")
}
