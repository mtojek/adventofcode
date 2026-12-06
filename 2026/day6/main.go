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

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()

		r := strings.Split(row, "-")
		id, err := strconv.Atoi(r[0])
		if err != nil {
			log.Fatal(err)
		}
		nodes[id] = true

		p := strings.Split(r[1], ",")
		for _, pp := range p {
			ppp, err := strconv.Atoi(pp)
			if err != nil {
				log.Fatal(err)
			}
			nodes[ppp] = true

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
