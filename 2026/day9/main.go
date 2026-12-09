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

// Directions: up, right, down, left
var connections = map[byte][4]bool{
	'F': {false, true, true, false},
	'7': {false, false, true, true},
	'L': {true, true, false, false},
	'J': {true, false, false, true},
	'|': {true, false, true, false},
	'-': {false, true, false, true},
	'#': {false, false, false, false},
}

var directions = [][2]int{
	{0, -1}, // up
	{1, 0},  // right
	{0, 1},  // down
	{-1, 0}, // left
}

type tile struct {
	options map[byte]bool
}

func main() {
	f, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	mainboard := bytes.Split(bytes.TrimSpace(f), []byte("\n"))
	draw(mainboard)
	fmt.Println()

	rebuild(mainboard)
	draw(mainboard)

	fmt.Println("Print time:", printTime(mainboard))
}

func rebuild(board [][]byte) {
	var tiles [][]tile

	// Prepare tiles option board.
	for _, row := range board {
		tileRow := make([]tile, len(row))

		for i := 0; i < len(row); i++ {
			if row[i] != '.' {
				tileRow[i] = tile{
					options: map[byte]bool{row[i]: true},
				}
			} else {
				tileRow[i] = tile{
					options: map[byte]bool{
						'F': true,
						'7': true,
						'L': true,
						'J': true,
						'|': true,
						'-': true,
					},
				}
			}
		}

		tiles = append(tiles, tileRow)
	}

	solution := solve(tiles)
	if solution == nil {
		log.Fatal("No solution found")
	}

	// Copy the solution back to the board.
	for y := range solution {
		for x := range solution[y] {
			for option := range solution[y][x].options {
				board[y][x] = option
			}
		}
	}
}

func solve(tiles [][]tile) [][]tile {
	// impossible option
	if !propagate(tiles) {
		return nil
	}

	// reject prematurely closed circuits
	if hasPrematureLoop(tiles) {
		return nil
	}

	// find a tile with the fewest remaining options
	bx, by, minOptions := -1, -1, 7

	for y, row := range tiles {
		for x, t := range row {
			n := len(t.options)

			if n > 1 && n < minOptions {
				bx = x
				by = y
				minOptions = n
			}
		}
	}

	// all tiles are resolved!
	if bx == -1 {
		return tiles
	}

	// try each remaining option.
	for option := range tiles[by][bx].options {
		next := cloneTiles(tiles)
		next[by][bx].options = map[byte]bool{option: true}

		if result := solve(next); result != nil {
			return result
		}
	}

	return nil
}

func propagate(tiles [][]tile) bool {
	changed := true

	for changed {
		changed = false

		for y := range tiles {
			for x := range tiles[y] {
				t := &tiles[y][x]

				for option := range t.options {
					if !isPossible(tiles, x, y, option) {
						delete(t.options, option)
						changed = true
					}
				}

				if len(t.options) == 0 {
					return false
				}
			}
		}
	}

	return true
}

func isPossible(tiles [][]tile, x, y int, option byte) bool {
	for dir, delta := range directions {
		nx := x + delta[0]
		ny := y + delta[1]

		connected := connections[option][dir]

		// board boundary
		if ny < 0 || ny >= len(tiles) ||
			nx < 0 || nx >= len(tiles[ny]) {
			if connected {
				return false
			}
			continue
		}

		opposite := (dir + 2) % 4
		compatible := false

		// find at least one compatible neighbour option
		for neighbour := range tiles[ny][nx].options {
			if connected == connections[neighbour][opposite] {
				compatible = true
				break
			}
		}

		if !compatible {
			return false
		}
	}

	return true
}

func hasPrematureLoop(tiles [][]tile) bool {
	// ccount all non-obstruction tiles
	total := 0

	for _, row := range tiles {
		for _, t := range row {
			if !t.options['#'] {
				total++
			}
		}
	}

	seen := map[[2]int]bool{}

	for y, row := range tiles {
		for x, t := range row {
			p := [2]int{x, y}

			if t.options['#'] || seen[p] {
				continue
			}

			// explore the connected component using DFS
			stack := [][2]int{p}
			seen[p] = true

			size, degreeSum := 0, 0

			for len(stack) > 0 {
				p = stack[len(stack)-1]
				stack = stack[:len(stack)-1]

				size++

				for dir, delta := range directions {
					if !hasGuaranteedConnection(tiles[p[1]][p[0]], dir) {
						continue
					}

					degreeSum++

					n := [2]int{
						p[0] + delta[0],
						p[1] + delta[1],
					}

					if !seen[n] {
						seen[n] = true
						stack = append(stack, n)
					}
				}
			}

			// closed loop must contain every trace
			if degreeSum == 2*size && size < total {
				return true
			}
		}
	}

	return false
}

func hasGuaranteedConnection(t tile, dir int) bool {
	for option := range t.options {
		if !connections[option][dir] {
			return false
		}
	}

	return len(t.options) > 0
}

func cloneTiles(tiles [][]tile) [][]tile {
	result := make([][]tile, len(tiles))

	for y, row := range tiles {
		result[y] = make([]tile, len(row))

		for x, t := range row {
			result[y][x].options = make(map[byte]bool)

			for option := range t.options {
				result[y][x].options[option] = true
			}
		}
	}

	return result
}

func printTime(board [][]byte) int {
	costs := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	total := 0

	for y, row := range board {
		for x, c := range row {
			total += costs[c] * (1 + y + 1000*x)
		}
	}

	return total
}

func draw(board [][]byte) {
	for _, row := range board {
		fmt.Println(string(row))
	}
}
