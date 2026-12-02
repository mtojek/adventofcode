package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

const (
	inputFile = "input0.txt"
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

func part2(ptr *node, program []byte) {

}

func main() {
	v := node{id: 'v'}
	b := node{id: 'b', next: &v}
	g := node{id: 'g', next: &b}
	y := node{id: 'y', next: &g}
	o := node{id: 'o', next: &y}
	r := node{id: 'r', next: &o}
	v.next = &r

	program, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	program = bytes.TrimSpace(program)

	ptr := &r

	total(ptr, program) // part1
	part2(ptr, program)
}
