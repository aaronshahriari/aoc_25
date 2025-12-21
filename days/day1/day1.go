package day1

import (
	"aoc_25/utils"
	"fmt"
	"strconv"
	"strings"
)

func Solve() (int, string) {
	data := utils.ReadFile("day1", true)

	pt1_result := pt1(data)
	fmt.Println()
	fmt.Println(pt1_result)

	return pt1_result, ""
}

func convertInt(str string) int {
	num, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("Error:", err)
	}
	return num
}

func left(curr_value int, amount int) int {
	result := (curr_value - amount) + 100
	return max(result, -result) % 100
}

func right(curr_value int, amount int) int {
	result := (curr_value + amount)
	return max(result, -result) % 100
}

func pt1(positions string) int {
	updated_val := 50
	var count int

	for value := range strings.SplitSeq(strings.Trim(positions, "\n"), "\n") {
		amount := convertInt(value[1:])
		switch dir := value[:1]; dir {
		case "L":
			updated_val = left(updated_val, amount)
			fmt.Println(updated_val)
		case "R":
			updated_val = right(updated_val, amount)
			fmt.Println(updated_val)
		default:
			fmt.Println("Not Going")
		}

		if updated_val == 0 {
			count += 1
		}
	}

	return count
}

func pt2() {}
