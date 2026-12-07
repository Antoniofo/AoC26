package main

import (
	"fmt"
	"os"
	"strings"
)

const INPUT_FILE = "input.txt"

func ReadInput(file string) []string {

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error reading file: %s\n", err.Error())
		os.Exit(1)
	}

	return strings.Split(string(data), "\r\n")

}

func CalculateInstruction(line string) int {

	length := len(line)

	freeInstruction := strings.Repeat("?", length)

	if freeInstruction == line {
		return 1
	}

	//TODO CALCULATE FOR NON-FREE instruction

	fmt.Println(line)

	return 0
}

func main() {
	lines := ReadInput(INPUT_FILE)

	count := 0

	for _, line := range lines {
		count += CalculateInstruction(line)
	}

	fmt.Println(count)
}
