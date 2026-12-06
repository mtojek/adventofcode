package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	inputFile = "input.txt"
)

func main() {
	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	nodes := map[int]bool{}
	neighbours := map[int][]int{}

	maxID := 0

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()

		r := strings.Split(row, "-")
		id, err := strconv.Atoi(r[0])
		if err != nil {
			log.Fatal(err)
		}
		nodes[id] = true

		if id > maxID {
			maxID = id
		}

		p := strings.Split(r[1], ",")
		for _, pp := range p {
			ppp, err := strconv.Atoi(pp)
			if err != nil {
				log.Fatal(err)
			}
			nodes[ppp] = true

			if ppp > maxID {
				maxID = id
			}

			link(neighbours, id, ppp)
		}
	}

	// find corners
	c := corners(neighbours)
	fmt.Println(c)

	d := int(math.Sqrt(float64(len(neighbours)))) // nodes in row
	fmt.Println(d)

	matches := map[int]int{}

	for _, corner := range c {
		for id, distance := range bfs(neighbours, corner) {
			if distance == d-1 {
				matches[id]++
			}
		}
	}

	for id, count := range matches {
		if count == 4 {
			fmt.Println("center:", id)
		}
	}

	// part 2
	da := bfs(neighbours, c[0])

	// Find an adjacent corner.
	var cornerB int
	for _, corner := range c {
		if da[corner] == d-1 {
			cornerB = corner
			break
		}
	}

	db := bfs(neighbours, cornerB)

	// Calculate local coordinates
	coords := func(id int) (int, int) {
		x := (da[id] - db[id] + d - 1) / 2
		y := da[id] - x
		return x, y
	}

	// 8 orientations
	for v := 0; v < 8; v++ {
		x1, y1 := coords(1)
		x2, y2 := coords(2)
		x3, y3 := coords(3)

		x1, y1 = transform(x1, y1, d, v)
		x2, y2 = transform(x2, y2, d, v)
		x3, y3 = transform(x3, y3, d, v)

		// Calculate translation to land in (47,30)
		dx := 47 - x1
		dy := 30 - y1

		if x2+dx != 29 || y2+dy != 59 {
			continue
		}
		if x3+dx != 56 || y3+dy != 35 {
			continue
		}

		// Final
		x, y := coords(maxID)
		x, y = transform(x, y, d, v)

		fmt.Printf("result: %d,%d\n", x+dx, y+dy)
		return
	}
}

func transform(x, y, d, variant int) (int, int) {
	if variant >= 4 { // flip
		x = d - 1 - x
	}
	for i := 0; i < variant%4; i++ { // rotate
		x, y = d-1-y, x
	}
	return x, y
}

func bfs(neighbours map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]

		for _, n := range neighbours[id] {
			if _, visited := dist[n]; visited {
				continue
			}

			dist[n] = dist[id] + 1
			queue = append(queue, n)
		}
	}

	return dist
}

func corners(m map[int][]int) []int {
	var c []int
	for id, neigh := range m {
		if len(neigh) == 2 {
			c = append(c, id)
		}
	}
	return c
}

func link(m map[int][]int, from, to int) {
	// from
	if _, ok := m[from]; !ok {
		m[from] = []int{}
	}
	f := m[from]
	if !slices.Contains(f, to) {
		m[from] = append(f, to)
	}

	// to
	if _, ok := m[to]; !ok {
		m[to] = []int{}
	}
	t := m[to]
	if !slices.Contains(t, from) {
		m[to] = append(t, from)
	}
}
