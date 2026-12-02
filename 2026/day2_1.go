package main

import (
	"fmt"
	"log"
)

func day2_1() {
	lines := readInput("input/input2.txt")

	if len(lines) != 1 {
		log.Fatal("Invalid line numbers")
	}

	line := lines[0]

	patternMap := map[byte]map[byte]int{
		'r': {'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
		'o': {'y': 1, 'g': 2, 'b': 3, 'v': 4, 'r': 5},
		'y': {'g': 1, 'b': 2, 'v': 3, 'r': 4, 'o': 5},
		'g': {'b': 1, 'v': 2, 'r': 3, 'o': 4, 'y': 5},
		'b': {'v': 1, 'r': 2, 'o': 3, 'y': 4, 'g': 5},
		'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5},
	}

	result := 0

	start := byte('r')

	for _, c := range line {
		v, ok := patternMap[start]
		if !ok {
			log.Fatal("invalid pattern color")
		}

		if start == byte(c) {
			result += len(patternMap)
			continue
		}

		steps, ok := v[byte(c)]
		if !ok {
			log.Fatal("invalid pattern color")
		}

		start = byte(c)
		result += steps
	}

	fmt.Println("Day 2 - Puzzle 1:", result)
}
