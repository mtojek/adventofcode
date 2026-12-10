package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"slices"
)

const (
	inputFile = "input.txt"
)

type Direction struct {
	dx, dy int
	move   byte
}

var directions = []Direction{
	{0, -1, 'U'},
	{1, 0, 'R'},
	{0, 1, 'D'},
	{-1, 0, 'L'},
}

type Point struct {
	X, Y int
}

type State []Point

type Node struct {
	state State
	g     int
	h     int
}

func main() {
	// Load input data
	f, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	blobRegions := bytes.Split(bytes.TrimSpace(f), []byte("\n\n"))

	var regions [][][]byte
	for _, blob := range blobRegions {
		regions = append(regions, bytes.Split(blob, []byte("\n")))
	}

	//part1(regions)
	part2(regions)
}

func part2(regions [][][]byte) {
	result := 1

	for _, region := range regions {
		start := State(findPoints(region, '@'))
		shelters := findPoints(region, 'S')
		distances := buildDistances(region, shelters)

		steps := astar(region, start, distances)
		result *= steps
	}

	fmt.Println(result)
}

func astar(region [][]byte, start State, distances map[Point]int) int {
	visited := map[string]bool{}

	queue := []Node{
		{
			state: start,
			g:     0,
			h:     heuristic(start, distances),
		},
	}

	for len(queue) > 0 {
		var curr Node
		curr, queue = popBest(queue)

		key := stateKey(curr.state)
		if visited[key] {
			continue
		}
		visited[key] = true

		if curr.h == 0 {
			return curr.g
		}

		for _, d := range directions {
			next := broadcast(region, curr.state, d.dx, d.dy)

			if visited[stateKey(next)] {
				continue
			}

			queue = append(queue, Node{
				state: next,
				g:     curr.g + 1,
				h:     heuristic(next, distances),
			})
		}
	}

	return -1
}

func popBest(queue []Node) (Node, []Node) {
	best := 0

	for i := 1; i < len(queue); i++ {
		if queue[i].g+queue[i].h < queue[best].g+queue[best].h {
			best = i
		}
	}

	node := queue[best]
	queue[best] = queue[len(queue)-1]
	queue = queue[:len(queue)-1]
	return node, queue
}

func stateKey(state State) string {
	return fmt.Sprint(state)
}

func broadcast(region [][]byte, state State, dx, dy int) State {
	next := make(State, len(state))

	for i, robot := range state {
		p := Point{robot.X + dx, robot.Y + dy}

		if region[p.Y][p.X] == '#' {
			next[i] = robot
		} else {
			next[i] = p
		}
	}

	return next
}

func heuristic(state State, distances map[Point]int) int {
	h := 0

	for _, robot := range state {
		h = max(h, distances[robot])
	}

	return h
}

func buildDistances(region [][]byte, shelters []Point) map[Point]int {
	queue := slices.Clone(shelters)
	distances := map[Point]int{}

	for _, shelter := range shelters {
		distances[shelter] = 0
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range directions {
			next := Point{curr.X + d.dx, curr.Y + d.dy}

			if region[next.Y][next.X] == '#' {
				continue
			}

			if _, visited := distances[next]; visited {
				continue
			}

			distances[next] = distances[curr] + 1
			queue = append(queue, next)
		}
	}

	return distances
}

func part1(regions [][][]byte) {
	result := 1
	for _, region := range regions {
		robots := findPoints(region, '@')

		total := 0
		for _, robot := range robots {
			path := bfs(region, robot)
			fmt.Println(string(path), len(path))

			total += len(path)
		}
		result *= total
	}

	fmt.Println(result)
}

type Parent struct {
	point Point
	move  byte
}

func bfs(region [][]byte, start Point) []byte {
	queue := []Point{start}
	visited := map[Point]bool{start: true}
	parents := map[Point]Parent{}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if region[curr.Y][curr.X] == 'S' {
			return reconstructPath(parents, start, curr)
		}

		for _, d := range directions {
			next := Point{curr.X + d.dx, curr.Y + d.dy}

			if visited[next] || region[next.Y][next.X] == '#' {
				continue
			}

			visited[next] = true
			parents[next] = Parent{curr, d.move}
			queue = append(queue, next)
		}
	}

	return nil
}

func reconstructPath(parents map[Point]Parent, start, end Point) []byte {
	var path []byte

	for curr := end; curr != start; {
		parent := parents[curr]
		path = append(path, parent.move)
		curr = parent.point
	}

	slices.Reverse(path)
	return path
}

func findPoints(region [][]byte, needle byte) []Point {
	var robots []Point

	for y, row := range region {
		for x, cell := range row {
			if cell == needle {
				robots = append(robots, Point{x, y})
			}
		}
	}

	return robots
}
