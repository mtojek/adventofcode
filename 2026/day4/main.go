package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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

	total := 0

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()
		barcode := []byte(row)

		total += instruction(barcode)
	}

	fmt.Println(total)
}

func instruction(barcode []byte) int {
	pattern := 0
	for {
		codes, ok := printer(pattern)
		if ok {
			if match(barcode, codes) {
				return len(codes)
			}
		}
		pattern++
	}
}

var repl = strings.NewReplacer("1", "r", "2", "o", "3", "y", "4", "g", "5", "b", "6", "v")

func printer(pattern int) ([]byte, bool) {
	r := strconv.FormatInt(int64(pattern), 7)
	if strings.Contains(r, "0") {
		return nil, false
	}
	return []byte(repl.Replace(r)), true
}

func match(barcode, codes []byte) bool {
	i := 0
	for _, b := range barcode {
		if b == codes[i] || b == '?' {
			i++
		} else {
			return false
		}

		if i == len(codes) {
			i = 0
		}
	}
	return true
}
