package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"
)

func day1_1() {
	lines := readInput("input/input1.txt")

	countMap := make(map[int64]int, 0)

	for _, line := range lines {
		num, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			log.Fatal(err)
		}

		_, ok := countMap[num]
		if !ok {
			countMap[num] = 1
		} else {
			countMap[num] += 1
		}
	}

	numbers := make([]int64, 0)
	for key := range countMap {
		numbers = append(numbers, key)
	}

	sort.Slice(numbers, func(a, b int) bool {
		return countMap[numbers[a]] > countMap[numbers[b]]
	})

	var result int64
	result = 1
	for _, num := range numbers[:3] {
		result *= num
	}

	fmt.Println("Day 1 - Puzzle 1:", result)
}
