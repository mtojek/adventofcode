package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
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

	var rows [][]byte
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()
		rows = append(rows, []byte(row))
	}

	part1(rows)
	part2(rows)
}

func part1(rows [][]byte) {
	total := 0
	for _, barcode := range rows {
		split := instruction(barcode)
		fmt.Println(split)
		total += split
	}
	fmt.Println("part1 = ", total)
}

func part2(rows [][]byte) {
	oneRow := bytes.Join(rows, []byte{})
	total := instruction(oneRow)
	fmt.Println("part2 = ", total)
}

func instruction(barcode []byte) int {
	split := 1
	for split <= len(barcode) {
		if check(barcode, split) {
			return split
		}
		split++
	}
	panic("developer error")
}

func check(barcode []byte, split int) bool {
	for i := 0; i < split; i++ {
		var c byte = '?'
		for j := 0; j < len(barcode); j += split {
			if j+i == len(barcode) {
				return true
			}

			b := barcode[j+i]
			if c == '?' && b != '?' {
				c = b
			} else if c != '?' && b == '?' {
				continue
			} else if c != '?' && b != c {
				return false
			}
		}
	}
	return true
}
