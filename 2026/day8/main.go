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

	scanner := bufio.NewScanner(f)
	scanner.Scan()
	rowSeed := scanner.Text()
	scanner.Scan()
	rowPasswordStart := scanner.Text()
	scanner.Scan()
	rowPasswordLength := scanner.Text()

	seed := strings.Split(rowSeed, ": ")[1]
	passwordStart, err := strconv.Atoi(strings.Split(rowPasswordStart, ": ")[1])
	if err != nil {
		log.Fatal(err)
	}
	passwordLength, err := strconv.Atoi(strings.Split(rowPasswordLength, ": ")[1])
	if err != nil {
		log.Fatal(err)
	}

	var sb strings.Builder
	sb.WriteString(seed)

	n := 0
	for len(sb.String()) < passwordStart+passwordLength {
		for i := n + n; i >= n; i-- {
			c := sb.String()[i]
			//fmt.Println(string(c))
			sb.WriteByte(c)
		}
		n++
	}

	out := sb.String()
	fmt.Println(out)
	password := out[passwordStart-1 : passwordStart-1+passwordLength]
	fmt.Println(password)

	part2(seed, passwordStart+100000000000000, passwordLength)
}

func part2(seed string, passwordStart, passwordLength int) {
	var sb strings.Builder
	for i := 0; i < passwordLength; i++ {
		sb.WriteByte(charAt(seed, passwordStart-1+i))
	}
	fmt.Println(sb.String())
}

func charAt(seed string, idx int) byte {
	size := len(seed)

	for idx >= size {
		n := findStep(size, idx)
		offset := idx - length(size, n-1)

		idx = 2*n - 2 - offset
	}

	return seed[idx]
}

func findStep(size, idx int) int {
	lo, hi := 1, 1
	for length(size, hi) <= idx {
		lo = hi + 1
		hi *= 2
	}

	for lo < hi {
		mid := (lo + hi) / 2
		if length(size, mid) <= idx {
			lo = mid + 1
		} else {
			hi = mid
		}
	}

	return lo
}

func length(size, n int) int {
	return size + n*(n+1)/2
}
