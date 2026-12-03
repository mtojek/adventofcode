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
		for x := 0; x < len(board[y]); x++ {
			if board[y][x] == '#' {
				// top-left corner found

				for i := x + 1; i < len(board[y]); i++ {
					if x == len(board[y]) {
						break
					}

					if board[y][i] == '#' {
						// top-right corner found
						d := i - x

						if y+d < len(board) &&
							board[y+d][x] == '#' && board[y+d][i] == '#' {
							total++
						}
					}
				}
			}
		}
	}

	fmt.Println(total)

}
