package day1

import (
	"aoc_25/utils"
	"fmt"
	"strings"
)

func Solve() (string, string) {
	data := utils.ReadFile("day1", true)

	// fmt.Println(data)
	pt1(data)

	return "", ""
}

func getDirections(positions string) []string {
	// loop directions L, R
	var direction []string
	for value := range strings.SplitSeq(strings.Trim(positions, "\n"), "\n") {
		direction = append(direction, string(value[0]))
	}

	return direction
}

func pt1(positions string) {
	// start := 50
	directions := getDirections(positions)

	for _, dir := range directions {
		switch dir {
		case "L":
			fmt.Println("Going Left")
		case "R":
			fmt.Println("Going Right")
		default:
			fmt.Println("Not Going")
		}
	}
}

func pt2() {}
