package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

const (
	inputFile = "input.txt"
)

const (
	Top = iota
	Right
	Bottom
	Left
)

type Point struct {
	x, y int
}

type Position struct {
	x, y int
	side int
}

type Move struct {
	pos  Position
	cost int64
}

// stores the shortest path between each pair of room doors
// (Top, Right, Bottom, Left), -1 indicates no connection
type Distances [4][4]int64

type Room struct {
	recursive [][]byte
	mundane   [][]byte
	distances Distances
}

var directions = []Point{
	{0, -1}, // top
	{1, 0},  // right
	{0, 1},  // bottom
	{-1, 0}, // left
}

func main() {
	data, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	rooms := parse(data)

	// calculate distances in mundane rooms
	for _, room := range rooms {
		room.distances = calculateMundaneDistances(room.mundane)
	}

	// expand rooms using distances from the previous level
	for level := 1; level <= 9; level++ {
		expand(rooms)
		fmt.Println(level, rooms['T'].distances[Left][Right])
	}

	fmt.Println(rooms['T'].distances[Left][Right])
}

func parse(data []byte) map[byte]*Room {
	rooms := map[byte]*Room{}
	var room *Room

	for _, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		switch {
		case bytes.HasPrefix(line, []byte(`Room "`)):
			name := line[6]
			room = &Room{}
			rooms[name] = room

		case line[0] == '#' || line[0] == '.':
			room.mundane = append(room.mundane, line)

		default:
			room.recursive = append(room.recursive, line)
		}
	}

	return rooms
}

func doors(size int) [4]Point {
	mid := size / 2

	return [4]Point{
		{mid, 0},        // top
		{size - 1, mid}, // right
		{mid, size - 1}, // bottom
		{0, mid},        // left
	}
}

func inBounds(grid [][]byte, x, y int) bool {
	return x >= 0 && x < len(grid[0]) &&
		y >= 0 && y < len(grid)
}

func calculateMundaneDistances(grid [][]byte) Distances {
	var distances Distances
	points := doors(len(grid))

	for i, start := range points {
		costs := bfs(grid, start)

		for j, end := range points {
			if cost, ok := costs[end]; ok {
				distances[i][j] = cost
			} else {
				distances[i][j] = -1
			}
		}
	}

	return distances
}

func bfs(grid [][]byte, start Point) map[Point]int64 {
	distances := map[Point]int64{start: 0}
	queue := []Point{start}

	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]

		for _, d := range directions {
			next := Point{p.x + d.x, p.y + d.y}

			if !inBounds(grid, next.x, next.y) {
				continue
			}

			if grid[next.y][next.x] == '#' {
				continue
			}

			if _, ok := distances[next]; ok {
				continue
			}

			distances[next] = distances[p] + 1
			queue = append(queue, next)
		}
	}

	return distances
}

func expand(rooms map[byte]*Room) {
	next := map[byte]Distances{}

	// calculate new distances using the previous level
	for name, room := range rooms {
		next[name] = calculateRecursiveDistances(
			room.recursive, rooms,
		)
	}

	// update all rooms once the level is complete
	for name, distances := range next {
		rooms[name].distances = distances
	}
}

func calculateRecursiveDistances(
	grid [][]byte,
	rooms map[byte]*Room,
) Distances {
	var distances Distances
	var positions [4]Position

	for side, p := range doors(len(grid)) {
		positions[side] = Position{p.x, p.y, side}
	}

	for i, start := range positions {
		costs := dijkstra(grid, rooms, start)

		for j, end := range positions {
			if cost, ok := costs[end]; ok {
				distances[i][j] = cost
			} else {
				distances[i][j] = -1
			}
		}
	}

	return distances
}

func dijkstra(
	grid [][]byte,
	rooms map[byte]*Room,
	start Position,
) map[Position]int64 {
	distances := map[Position]int64{start: 0}
	queue := []Move{{pos: start, cost: 0}}

	for len(queue) > 0 {
		// find the cheapest state
		idx := 0
		for i := range queue {
			if queue[i].cost < queue[idx].cost {
				idx = i
			}
		}

		current := queue[idx]
		queue = append(queue[:idx], queue[idx+1:]...)

		// skip outdated states
		if current.cost > distances[current.pos] {
			continue
		}

		for _, move := range neighbors(grid, rooms, current.pos) {
			cost := current.cost + move.cost

			if old, ok := distances[move.pos]; ok && old <= cost {
				continue
			}

			distances[move.pos] = cost
			queue = append(queue, Move{
				pos:  move.pos,
				cost: cost,
			})
		}
	}

	return distances
}

func neighbors(
	grid [][]byte,
	rooms map[byte]*Room,
	pos Position,
) []Move {
	var moves []Move

	room := rooms[grid[pos.y][pos.x]]

	// move between doors within the current room
	for side := 0; side < 4; side++ {
		if side == pos.side {
			continue
		}

		cost := room.distances[pos.side][side]
		if cost == -1 {
			continue
		}

		moves = append(moves, Move{
			pos:  Position{pos.x, pos.y, side},
			cost: cost,
		})
	}

	// move through the current door into an adjacent room
	d := directions[pos.side]
	x := pos.x + d.x
	y := pos.y + d.y

	if inBounds(grid, x, y) {
		moves = append(moves, Move{
			pos:  Position{x, y, (pos.side + 2) % 4},
			cost: 1,
		})
	}

	return moves
}
