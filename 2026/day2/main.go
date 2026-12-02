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

type node struct {
	id   byte
	next *node
}

func total(ptr *node, program []byte) {
	steps := 0
	for _, c := range program {
		first := true

		for {
			if ptr.id == c && !first {
				break
			}
			first = false

			ptr = ptr.next
			steps++
		}
	}

	fmt.Println("steps = ", steps)
}

func part2(program []byte) {
	v := node{id: 'v'}
	b := node{id: 'b', next: &v}
	g := node{id: 'g', next: &b}
	y := node{id: 'y', next: &g}
	o := node{id: 'o', next: &y}
	r := node{id: 'r', next: &o}
	v.next = &r
	ptr := &r

	var buf bytes.Buffer
	longestFirst := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	for _, lf := range longestFirst {
		c := 0
		for _, p := range program {
			if p == lf {
				c++
			}
		}

		for i := 0; i < c; i++ {
			buf.WriteByte(lf)
		}
	}

	total(ptr, buf.Bytes())
}

func main() {
	program, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	program = bytes.TrimSpace(program)

	v := node{id: 'v'}
	b := node{id: 'b', next: &v}
	g := node{id: 'g', next: &b}
	y := node{id: 'y', next: &g}
	o := node{id: 'o', next: &y}
	r := node{id: 'r', next: &o}
	v.next = &r
	ptr := &r
	total(ptr, program) // part1

	part2(program)
}
