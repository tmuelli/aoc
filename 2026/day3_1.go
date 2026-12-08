package main

import (
	"fmt"
	"math"
)

type matrix struct {
	field   [][]uint8
	maxSize int
}

func (m *matrix) transform(lines []string) {
	m.field = make([][]uint8, len(lines))

	for i, line := range lines {
		for _, char := range line {
			var v uint8 = 0

			if char == '#' {
				v = 1
			}

			m.field[i] = append(m.field[i], v)
		}
	}

	m.maxSize = len(m.field[0])
}

func day3_1() {
	lines := readInput("input/input3.txt")

	var matrix matrix
	matrix.transform(lines)

	result := 0

	for i := matrix.maxSize - 1; i >= 0; i-- {
		for j := matrix.maxSize - 1; j >= 0; j-- {
			if i == 0 || j == 0 {
				continue
			}

			dist := int(math.Min(float64(i), float64(j)))

			for k := range dist {
				step := k + 1

				org := matrix.field[i][j]
				top := matrix.field[i-step][j]
				left := matrix.field[i][j-step]
				topLeft := matrix.field[i-step][j-step]

				if org != 0 && top != 0 && left != 0 && topLeft != 0 {
					result += 1
				}
			}
		}
	}

	fmt.Println("Day 3 - Puzzle 1:", result)
}
