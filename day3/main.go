package main

import (
	"fmt"
	"os"
	"slices"
)

const INPUT_FILE = "input.txt"

var w int
var h int

type Point struct {
	x, y int
}

func ReadInput(file string) []Point {

	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error reading file: %s\n", err.Error())
		os.Exit(1)
	}

	var points []Point

	x := 0
	y := 0
	for _, p := range string(content) {
		if p == '#' {
			points = append(points, Point{y, x})
		}
		if string(p) == "\n" {
			w = x - 1
			y++
			x = 0
			continue
		}
		x++
	}
	h = y + 1

	return points
}

func FindNumberOfCornerSquare(points []Point) int {

	count := 0
	for _, j := range points {
		for k := 1; k < w; k++ {
			testPoint := Point{j.x, j.y + k}
			if slices.Contains(points, testPoint) {

				testPointEnd := Point{j.x + k, j.y + k}
				testPoint = Point{j.x + k, j.y}

				if !slices.Contains(points, testPoint) {
					continue
				}
				if !slices.Contains(points, testPointEnd) {
					continue
				}
				count++
			}
		}

	}

	return count
}

func FindNumberOfCornerSquareRotated(points []Point) int {

	count := 0
	for _, v1 := range points {

		for _, v2 := range points {
			if v1.x > v2.x || (v1.x == v2.x && v1.y >= v2.y) {
				continue
			}

			firstVector := Point{v2.x - v1.x, v2.y - v1.y}
			rotation := []Point{
				{firstVector.y, -firstVector.x},
				{-firstVector.y, firstVector.x},
			}

			for _, rotated := range rotation {
				newPoint := Point{
					v1.x + rotated.x,
					v1.y + rotated.y,
				}

				newPoint2 := Point{
					v2.x + rotated.x,
					v2.y + rotated.y,
				}

				if slices.Contains(points, newPoint) && slices.Contains(points, newPoint2) {
					count++
				}

			}

		}

	}

	return count / 4
}

func main() {

	points := ReadInput(INPUT_FILE)

	fmt.Printf("W: %d, H: %d\n", w, h)

	fmt.Println(FindNumberOfCornerSquare(points))

	fmt.Println(FindNumberOfCornerSquareRotated(points))
}
