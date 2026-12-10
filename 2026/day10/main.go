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

	// Go Part 1
	result := 1
	for _, region := range regions {
		robots := findRobot(region)

		total := 0
		for _, robot := range robots {
			draw(region)
			path := bfs(region, robot)
			fmt.Println(string(path), len(path))

			total += len(path)
		}
		result *= total
	}

	fmt.Println(result)

	//    order od najmniejszych
	// mnozymy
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

func findRobot(region [][]byte) []Point {
	var robots []Point

	for y, row := range region {
		for x, cell := range row {
			if cell == '@' {
				robots = append(robots, Point{x, y})
			}
		}
	}

	return robots
}

func draw(rows [][]byte) {
	for _, row := range rows {
		fmt.Println(string(row))
	}
}
