package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strconv"
)

const (
	inputFile = "input.txt"
)

func main() {
	sButtons, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	bButtons := bytes.Split(sButtons, []byte(" "))

	var buttons [][]byte
	for _, b := range bButtons {
		bb := b[1 : len(b)-1]
		buttons = append(buttons, bb)
	}

	uniq := map[int]bool{}
	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				c := 0
				c = runInstruction(b1, c)
				c = runInstruction(b2, c)
				c = runInstruction(b3, c)
				uniq[c] = true
			}
		}
	}

	var total int
	for u := range uniq {
		total += u
	}
	fmt.Println(total)
}

func runInstruction(instruction []byte, result int) int {
	if instruction[0] == '*' {
		c, err := strconv.Atoi(string(instruction[1:]))
		if err != nil {
			log.Fatal(err)
		}

		return result * c
	}
	if instruction[0] == '/' {
		c, err := strconv.Atoi(string(instruction[1:]))
		if err != nil {
			log.Fatal(err)
		}

		return result / c
	}
	if bytes.Contains(instruction, []byte("->")) {
		instr := bytes.Split(instruction, []byte("->"))
		instr1 := instr[0]
		instr2 := instr[1]

		bResult := []byte(strconv.Itoa(result))
		bResult = bytes.ReplaceAll(bResult, instr1, instr2)
		c, err := strconv.Atoi(string(bResult))
		if err != nil {
			log.Fatal(err)
		}
		return c
	}
	if bytes.Contains(instruction, []byte("oct")) {
		oct := strconv.FormatInt(int64(result), 8)
		c, err := strconv.Atoi(oct)
		if err != nil {
			log.Fatal(err)
		}
		return c
	}
	if bytes.Contains(instruction, []byte("bksp")) {
		return result / 10
	}

	c, err := strconv.Atoi(string(instruction))
	if err != nil {
		log.Fatal(err)
	}
	return result*10 + c

}
