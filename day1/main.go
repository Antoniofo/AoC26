package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const INPUT_FILE = "input.txt"

func ReadInput(file string) []int {

	var result []int

	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error reading file: %s\n", err.Error())
		os.Exit(1)
	}

	lines := strings.Split(string(content), "\r\n")

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("Error reading file: %s\n", err.Error())
			os.Exit(1)
		}
		result = append(result, num)
	}

	return result
}

func FindThreeMostCommon(list []int) (int, int, int) {
	occurence := make(map[int]int)

	for _, j := range list {
		occurence[j]++

	}

	var table [3]int

	for i := 0; i < 3; i++ {

		max := 0
		finalKey := 0
		for key, value := range occurence {
			if value > max {
				max = value
				finalKey = key
			}

		}

		occurence[finalKey] = -1
		table[i] = finalKey
	}

	return table[0], table[1], table[2]
}

func FindThreeLeastCommon(list []int) (int, int, int) {
	occurence := make(map[int]int)

	for _, j := range list {
		occurence[j]++

	}

	var table [3]int

	for i := 0; i < 3; i++ {

		min := 255
		finalKey := 0
		for key, value := range occurence {
			if value < min {
				min = value
				finalKey = key
			}

		}

		occurence[finalKey] = 255
		table[i] = finalKey
	}

	return table[0], table[1], table[2]
}

func main() {

	lines := ReadInput(INPUT_FILE)

	first, second, third := FindThreeMostCommon(lines)

	fmt.Printf("First: %d\n", first)
	fmt.Printf("Second: %d\n", second)
	fmt.Printf("Third: %d\n", third)

	fmt.Printf("Final answer: %d\n", first*second*third)

	first, second, third = FindThreeLeastCommon(lines)

	fmt.Printf("First: %d\n", first)
	fmt.Printf("Second: %d\n", second)
	fmt.Printf("Third: %d\n", third)

	fmt.Printf("Final answer: %d\n", first*second*third)
}
