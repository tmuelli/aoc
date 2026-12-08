package main

import (
	"fmt"
	"math"
)

type coord struct {
	x int
	y int
}

func day3_2() {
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

			// ignore edge fields
			if j == matrix.maxSize-1 || j == 0 {
				continue
			}

			// count rotated squares
			for l := 0; l < (matrix.maxSize - 1 - j); l++ {

				for k := 0; k < j; k++ {
					// too less space => no square possible
					if (i - (k + l + 1)) <= 0 {
						continue
					}

					orgC := coord{x: i, y: j}
					topC := coord{x: i - (k + 1), y: j + l + 1}
					leftC := coord{x: i - (l + 1), y: j - (k + 1)}
					topLeftC := coord{x: i - (k + 2 + l), y: j - (k - l)}

					org := matrix.field[orgC.x][orgC.y]
					top := matrix.field[topC.x][topC.y]
					left := matrix.field[leftC.x][leftC.y]
					topLeft := matrix.field[topLeftC.x][topLeftC.y]

					if org != 0 && top != 0 && left != 0 && topLeft != 0 {
						result += 1
						//fmt.Printf("Found rotated square at: Org: %d, %d - Left: %d, %d - Top: %d, %d - TopLeft: %d, %d\n", orgC.x, orgC.y, leftC.x, leftC.y, topC.x, topC.y, topLeftC.x, topLeftC.y)
					}
				}

			}
		}
	}

	fmt.Println("Day 3 - Puzzle 1:", result)
}
