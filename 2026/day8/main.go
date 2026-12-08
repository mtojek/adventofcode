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
}
