package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
)

func day2_2() {
	lines := readInput("input/input2.txt")

	if len(lines) != 1 {
		log.Fatal("Invalid line numbers")
	}

	line := lines[0]

	var precedence = "oygbvr"
	patternMap := map[byte]map[byte]int{
		'r': {'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
		'o': {'y': 1, 'g': 2, 'b': 3, 'v': 4, 'r': 5},
		'y': {'g': 1, 'b': 2, 'v': 3, 'r': 4, 'o': 5},
		'g': {'b': 1, 'v': 2, 'r': 3, 'o': 4, 'y': 5},
		'b': {'v': 1, 'r': 2, 'o': 3, 'y': 4, 'g': 5},
		'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5},
	}

	byteLine := []byte(line)

	slices.SortFunc(byteLine, func(a, b byte) int {
		indexA := strings.IndexByte(precedence, a)
		indexB := strings.IndexByte(precedence, b)
		if indexA > indexB {
			return -1
		} else if indexA < indexB {
			return 1
		}

		return 0
	})

	result := 0

	start := byte('r')

	for _, b := range byteLine {
		v, ok := patternMap[start]
		if !ok {
			log.Fatal("invalid pattern color")
		}

		if start == b {
			result += len(patternMap)
			continue
		}

		steps, ok := v[b]
		if !ok {
			log.Fatal("invalid pattern color")
		}

		start = b
		result += steps
	}

	fmt.Println("Day 2 - Puzzle 2:", result)
}
