package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	inputFile = "input.txt"
)

type Interval struct {
	min, max int
}

func main() {
	//part1()
	part2()
}

func part1() {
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

			if direction == '<' && acc >= value {
				continue
			}
			if direction == '>' && acc <= value {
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

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(acc)
}

func part2() {
	f, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(string(f)), "\n")
	slices.Reverse(lines)

	accs := []Interval{{2026, 2026}}

	for i, line := range lines {
		calcCondition := strings.Split(line, " if ")

		var left, right string
		var op byte

		fmt.Sscanf(calcCondition[0],
			"acc = %s %c %s", &left, &op, &right)

		var value int
		if left == "acc" {
			value, err = strconv.Atoi(right)
		} else {
			value, err = strconv.Atoi(left)
		}
		if err != nil {
			log.Fatal(err)
		}

		var direction byte
		var threshold int

		if len(calcCondition) > 1 {
			fmt.Sscanf(calcCondition[1],
				"acc %c %d", &direction, &threshold)
		}

		var next []Interval
		for _, r := range accs {
			prev := reverse(r, op, value)

			if direction == 0 {
				next = append(next, prev)
				continue
			}

			matched, _ := split(prev, direction, threshold)
			_, unmatched := split(r, direction, threshold)

			if matched.min <= matched.max {
				next = append(next, matched)
			}

			if unmatched.min <= unmatched.max {
				next = append(next, unmatched)
			}
		}

		accs = merge(next)

		fmt.Printf("i: %d/%d, intervals: %d\n",
			i, len(lines), len(accs))
	}

	fmt.Println(count(accs))
}

func reverse(r Interval, op byte, value int) Interval {
	if op == '+' {
		return Interval{r.min - value, r.max - value}
	}

	return Interval{value - r.max, value - r.min}
}

func split(r Interval, direction byte, value int) (Interval, Interval) {
	if direction == '<' {
		return Interval{r.min, min(r.max, value-1)},
			Interval{max(r.min, value), r.max}
	}

	return Interval{max(r.min, value+1), r.max},
		Interval{r.min, min(r.max, value)}
}

func merge(rs []Interval) []Interval {
	slices.SortFunc(rs, func(a, b Interval) int {
		return cmp.Compare(a.min, b.min)
	})

	var merged []Interval

	for _, r := range rs {
		if len(merged) == 0 {
			merged = append(merged, r)
			continue
		}

		last := &merged[len(merged)-1]

		if r.min <= last.max+1 {
			last.max = max(last.max, r.max)
		} else {
			merged = append(merged, r)
		}
	}

	return merged
}

func count(rs []Interval) int {
	total := 0

	for _, r := range rs {
		total += r.max - r.min + 1
	}

	return total
}
