package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const (
	inputFile = "input.txt"
)

func main() {
	board := [][]byte{}

	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()

		board = append(board, []byte(row))
	}

	total := 0
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[0]); x++ {
			if board[y][x] == '#' {
				// top-left corner found
				for i := x + 1; i < len(board[0]); i++ {
					for j := y; j < len(board); j++ {
						if board[j][i] == '#' {
							// top-right corner found
							dx := i - x
							dy := j - y

							x1 := i - dy
							y1 := j + dx

							x2 := x1 - dx
							y2 := y1 - dy

							if tree(board, y1, x1) && tree(board, y2, x2) {
								total++
							}
						}
					}
				}
			}
		}
	}

	fmt.Println(total)
}

func tree(board [][]byte, y, x int) bool {
	if len(board) <= y || y < 0 {
		return false
	}
	if len(board[0]) <= x || x < 0 {
		return false
	}
	return board[y][x] == '#'
}
