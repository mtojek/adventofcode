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

	acc := 2026
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		calcCondition := strings.Split(line, " if ")

		if len(calcCondition) > 1 {
			condition := calcCondition[1]

			var direction byte
			var value int
			fmt.Sscanf(condition, "acc %c %d", &direction, &value)

			if direction == '<' && acc > value {
				continue
			}
			if direction == '>' && acc < value {
				continue
			}
		}

		calc := calcCondition[0]
		var left, right string
		var op byte
		fmt.Sscanf(calc, "acc = %s %c %s", &left, &op, &right)

		var a, b int
		if left == "acc" {
			a = acc
		} else {
			l, err := strconv.Atoi(left)
			if err != nil {
				log.Fatal(err)
			}
			a = l
		}

		if right == "acc" {
			b = acc
		} else {
			r, err := strconv.Atoi(right)
			if err != nil {
				log.Fatal(err)
			}
			b = r
		}

		if op == '+' {
			acc = a + b
		}
		if op == '-' {
			acc = a - b
		}
	}

	fmt.Println(acc)
}
