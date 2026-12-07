package main

import (
	"fmt"
	"os"
	"strings"
)

const WAYPOINTS = "roygbv"

const INPUT_FILE = "input.txt"

const (
	r = iota + 1
	o
	y
	g
	b
	v
)

func ReadInput(file string) string {

	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error reading file: %s\n", err.Error())
		os.Exit(1)
	}

	return string(content)
}

func CalculateTravel(program string) int {

	currentPosition := "r"
	hopCount := 0
	var hop int
	for _, instruction := range program {
		hop = GetNextPos(currentPosition, string(instruction))
		currentPosition = string(instruction)
		hopCount += hop
	}

	return hopCount
}

func GetNextPos(curPost, instruction string) int {
	if instruction == curPost {
		return 6
	}

	switch curPost {
	case "r":
		switch instruction {
		case "o":
			return o - 1
		case "y":
			return y - 1
		case "g":
			return g - 1
		case "b":
			return b - 1
		case "v":
			return v - 1
		}
	case "o":

		switch instruction {
		case "r":
			return 4 + r
		case "y":
			return y - 2
		case "g":
			return g - 2
		case "b":
			return b - 2
		case "v":
			return v - 2
		}

	case "y":

		switch instruction {
		case "r":
			return 3 + r
		case "o":
			return 3 + o
		case "g":
			return g - 3
		case "b":
			return b - 3
		case "v":
			return v - 3
		}
	case "g":
		switch instruction {
		case "r":
			return 2 + r
		case "o":
			return 2 + o
		case "y":
			return 2 + y
		case "b":
			return b - 4
		case "v":
			return v - 4
		}
	case "b":
		switch instruction {
		case "r":
			return r + 1
		case "o":
			return o + 1
		case "y":
			return 1 + y
		case "g":
			return 1 + g
		case "v":
			return v - 5
		}
	case "v":
		switch instruction {
		case "r":
			return r
		case "o":
			return o
		case "y":
			return y
		case "g":
			return g
		case "b":
			return b
		}

	default:
		fmt.Println("ERROR, ILLIINST")
		os.Exit(1)

	}
	return 0
}

func OptimizeProgram(program string) string {

	occ := make(map[string]int)

	for _, ist := range program {
		occ[string(ist)]++
	}

	var newPrg strings.Builder

	for i := 0; i < occ["r"]; i++ {
		newPrg.WriteString("r")
	}

	for i := 0; i < occ["v"]; i++ {
		newPrg.WriteString("v")
	}

	for i := 0; i < occ["b"]; i++ {
		newPrg.WriteString("b")
	}

	for i := 0; i < occ["g"]; i++ {
		newPrg.WriteString("g")
	}

	for i := 0; i < occ["y"]; i++ {
		newPrg.WriteString("y")
	}
	for i := 0; i < occ["o"]; i++ {
		newPrg.WriteString("o")
	}

	return newPrg.String()
}

func main() {

	program := ReadInput(INPUT_FILE)

	optimizedProgram := OptimizeProgram(program)

	fmt.Println(CalculateTravel(program))

	fmt.Println(CalculateTravel(optimizedProgram))

}
