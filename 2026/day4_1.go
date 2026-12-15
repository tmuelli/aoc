package main

import (
	"fmt"
	"strings"
)

func day4_1() {
	lines := readInput("input/input4.txt")

	result := 0

	for _, line := range lines {
		trimmed := strings.Trim(line, "?")

		if len(trimmed) == 0 || len(trimmed) == 1 {
			result += 1
			continue
		}

		chars := map[rune]struct{}{}
		for _, c := range line {
			if c == '?' {
				continue
			}

			if _, ok := chars[c]; !ok {
				chars[c] = struct{}{}
			}
		}

		modOp := len(chars)

		for {
			modMap := map[int]rune{}

			validOp := true
			for i, c := range trimmed {
				if c == '?' {
					continue
				}

				index := i % modOp

				_, ok := modMap[index]
				if !ok {
					modMap[index] = c
				} else {
					if modMap[index] != c {
						modOp += 1
						validOp = false
						break
					}
				}
			}

			if validOp {
				break
			}
		}

		result += modOp
	}

	fmt.Println("Day 4 - Puzzle 1:", result)
}
