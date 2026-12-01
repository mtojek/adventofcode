package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

const (
	inputFile = "input.txt"
)

func main() {
	part1()
	part2()
}

type item struct {
	id    int
	count int
}

func part1() {
	inventory := map[int]int{}

	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		sPart := scanner.Text()

		partID, err := strconv.Atoi(sPart)
		if err != nil {
			log.Fatal(err)
		}

		if c, ok := inventory[partID]; ok {
			inventory[partID] = c + 1
		} else {
			inventory[partID] = 1
		}
	}

	items := make([]item, len(inventory))

	i := 0
	for p, c := range inventory {
		items[i] = item{
			id:    p,
			count: c,
		}
		i++
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].count < items[j].count
	})

	ln := len(items)
	total := items[ln-1].id * items[ln-2].id * items[ln-3].id
	fmt.Println("total = ", total)
}

func part2() {
}
