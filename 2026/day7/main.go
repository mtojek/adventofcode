package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

const (
	inputFile = "input.txt"
	eps       = 1e-9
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

	locations := map[string][]location{}

	// Parse input.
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

			locations[name] = append(locations[name], location{
				at: &coordinates{x: x, y: y},
			})
		} else if strings.Contains(row, " is between ") {
			var name, left, right string

			_, err := fmt.Sscanf(row, "%s is between %s and %s", &name, &left, &right)
			if err != nil {
				log.Fatal(err)
			}

			locations[name] = append(locations[name], location{
				betweenLeft:  left,
				betweenRight: right,
			})
		} else if strings.Contains(row, " from ") {
			var name, from string
			var dx, dy int

			_, err := fmt.Sscanf(row, "%s is %d,%d from %s", &name, &dx, &dy, &from)
			if err != nil {
				log.Fatal(err)
			}

			locations[name] = append(locations[name], location{
				from: &coordinates{
					x: dx,
					y: dy,
				},
				fromName: from,
			})
		} else {
			panic("developer error")
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	x, y := find(locations, "SHOVEL")
	fmt.Printf("part 1: %d,%d\n", x, y)

	x, y = solve(locations, "X")
	fmt.Printf("part 2: %d,%d\n", x, y)
}

func find(locations map[string][]location, name string) (int, int) {
	locs, ok := locations[name]
	if !ok {
		panic("developer error: unknown location " + name)
	}

	// Keep the original behavior for part 1.
	loc := locs[len(locs)-1]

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

func solve(locations map[string][]location, target string) (int, int) {
	indexes := map[string]int{}

	register := func(name string) {
		if _, ok := indexes[name]; !ok {
			indexes[name] = len(indexes)
		}
	}

	m := 0

	for name, locs := range locations {
		register(name)

		for _, loc := range locs {
			m++

			if loc.fromName != "" {
				register(loc.fromName)
			}

			if loc.betweenLeft != "" {
				register(loc.betweenLeft)
				register(loc.betweenRight)
			}
		}
	}

	n := len(indexes)

	matrix := make([][]float64, m)
	for i := range matrix {
		matrix[i] = make([]float64, n+2)
	}

	i := 0

	for name, locs := range locations {
		for _, loc := range locs {
			row := matrix[i]

			switch {
			case loc.at != nil:
				// A = coordinates
				row[indexes[name]] = 1
				row[n] = float64(loc.at.x)
				row[n+1] = float64(loc.at.y)

			case loc.fromName != "":
				// B - A = offset
				row[indexes[name]] += 1
				row[indexes[loc.fromName]] -= 1
				row[n] = float64(loc.from.x)
				row[n+1] = float64(loc.from.y)

			case loc.betweenLeft != "":
				// 2C - A - B = 0
				row[indexes[name]] += 2
				row[indexes[loc.betweenLeft]] -= 1
				row[indexes[loc.betweenRight]] -= 1

			default:
				panic("unexpected location")
			}

			i++
		}
	}

	pivots := eliminate(matrix, n)

	for _, row := range matrix {
		zero := true

		for c := 0; c < n; c++ {
			if math.Abs(row[c]) > eps {
				zero = false
				break
			}
		}

		if zero && (math.Abs(row[n]) > eps ||
			math.Abs(row[n+1]) > eps) {
			panic("inconsistent equations")
		}
	}

	col, ok := indexes[target]
	if !ok {
		panic("unknown target: " + target)
	}

	r, ok := pivots[col]
	if !ok {
		panic("target is undetermined: " + target)
	}

	row := matrix[r]

	// We don't need to know every location, just the target.
	// Its coordinates must not depend on any remaining unknowns.
	for c := 0; c < n; c++ {
		if c != col && math.Abs(row[c]) > eps {
			panic("target is not uniquely determined")
		}
	}

	// Round to account for floating-point errors.
	return int(math.Round(row[n])), int(math.Round(row[n+1]))
}

func eliminate(matrix [][]float64, n int) map[int]int {
	m := len(matrix)

	pivotRow := 0
	pivots := map[int]int{}

	for col := 0; col < n && pivotRow < m; col++ {
		best := pivotRow

		for r := pivotRow + 1; r < m; r++ {
			if math.Abs(matrix[r][col]) > math.Abs(matrix[best][col]) {
				best = r
			}
		}

		if math.Abs(matrix[best][col]) < eps {
			continue
		}

		matrix[pivotRow], matrix[best] = matrix[best], matrix[pivotRow]
		divisor := matrix[pivotRow][col]
		for c := col; c < n+2; c++ {
			matrix[pivotRow][c] /= divisor
		}

		for r := 0; r < m; r++ {
			if r == pivotRow {
				continue
			}

			factor := matrix[r][col]
			if factor == 0 {
				continue
			}

			for c := col; c < n+2; c++ {
				matrix[r][c] -= factor * matrix[pivotRow][c]
			}
		}

		pivots[col] = pivotRow
		pivotRow++
	}

	return pivots
}
