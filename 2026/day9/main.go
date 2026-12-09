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

	winner byte
	locked bool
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

	// prepare tiles option board
	for _, row := range board {
		tileRow := make([]tile, len(row))

		for i := 0; i < len(row); i++ {
			if row[i] != '.' {
				tileRow[i] = tile{
					options: map[byte]bool{row[i]: true},
					winner:  row[i],
					locked:  true,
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

	// iterate through tiles
	changed := true
	for changed {
		changed = false

		for y := 0; y < len(tiles); y++ {
			for x := 0; x < len(tiles[y]); x++ {
				t := &tiles[y][x]

				if t.locked {
					continue
				}

				// eliminate impossible options
				for option := range t.options {
					if !isPossible(tiles, x, y, option) {
						delete(t.options, option)
						changed = true
					}
				}

				// lock tile if only one option remains
				if len(t.options) == 1 {
					for option := range t.options {
						t.winner = option
						t.locked = true
						board[y][x] = option
					}
				}
			}
		}
	}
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
