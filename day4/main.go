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

func ReadInputAsLine(file string) string {

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error reading file: %s\n", err.Error())
		os.Exit(1)
	}

	return strings.Join(strings.Split(string(data), "\r\n"), "")

}

func CalculateInstruction(line string) int {

	length := len(line)

	freeInstruction := strings.Repeat("?", length)

	// Contains only '?'
	if freeInstruction == line {
		return 1
	}

	// Doesn't contains '?'
	if !strings.Contains(line, "?") {
		var tester strings.Builder
		for _, char := range line {
			tester.WriteString(string(char))

			if TestPrintingPattern(tester.String(), line) {
				return len(tester.String())
			}
		}
	}

	for k := 1; k < length; k++ {
		pattern := make([]string, k)
		valid := true
		for i, color := range line {
			if color == '?' {
				continue
			}
			pos := i % k
			if pattern[pos] == "" {
				pattern[pos] = string(color)
			} else if pattern[pos] != string(color) {
				valid = false
				break
			}

		}

		if valid {
			return k
		}

	}

	return length
}

func TestPrintingPattern(pattern, line string) bool {
	length := len(line)
	test := strings.Repeat(pattern, length)

	return strings.Contains(test, line)
}

func main() {
	lines := ReadInput(INPUT_FILE)

	count := 0

	for _, line := range lines {
		count += CalculateInstruction(line)
	}

	fmt.Println(count)

	barcode := ReadInputAsLine(INPUT_FILE)

	barCodeCount := CalculateInstruction(barcode)

	fmt.Println(barCodeCount)
}
