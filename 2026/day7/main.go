package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	inputFile = "input.txt"
)

type coordinates struct {
	x int
	y int
}

type location struct {
	at *coordinates

	from     *coordinates
	fromName string

	betweenLeft  string
	betweenRight string
}

func main() {
	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	locations := map[string]location{}

	// Parse input

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()

		if strings.Contains(row, " at ") {
			var name string
			var x, y int

			_, err := fmt.Sscanf(row, "%s is at %d,%d", &name, &x, &y)
			if err != nil {
				log.Fatal(err)
			}

			locations[name] = location{
				at: &coordinates{x: x, y: y},
			}
		} else if strings.Contains(row, " is between ") {
			var name, left, right string

			_, err := fmt.Sscanf(row, "%s is between %s and %s", &name, &left, &right)
			if err != nil {
				log.Fatal(err)
			}

			locations[name] = location{
				betweenLeft:  left,
				betweenRight: right,
			}
		} else if strings.Contains(row, " from ") {
			var name, from string
			var dx, dy int

			_, err := fmt.Sscanf(row, "%s is %d,%d from %s", &name, &dx, &dy, &from)
			if err != nil {
				log.Fatal(err)
			}

			locations[name] = location{
				from: &coordinates{
					x: dx,
					y: dy,
				},
				fromName: from,
			}
		} else {
			panic("developer error")
		}
	}

	x, y := find(locations, "SHOVEL")
	fmt.Printf("%d,%d\n", x, y)
}

func find(locations map[string]location, name string) (int, int) {
	loc, ok := locations[name]
	if !ok {
		panic("developer error: unknown location")
	}

	if loc.at != nil {
		return loc.at.x, loc.at.y
	}
	if loc.fromName != "" {
		fromX, fromY := find(locations, loc.fromName)
		return loc.from.x + fromX, loc.from.y + fromY
	}
	if loc.betweenLeft != "" {
		leftX, leftY := find(locations, loc.betweenLeft)
		rightX, rightY := find(locations, loc.betweenRight)

		return (leftX + rightX) / 2, (leftY + rightY) / 2
	}

	panic("developer error: unexpected state")
}
