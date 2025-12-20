package utils

import (
	"log"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadFile(day string, example bool) string {
	curr_dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Cannot get current directory: %v", err)
	}

	path := ""
	filename := ""
	if example {
		filename = day + "_ex.txt"
		path = filepath.Join(curr_dir, "days", day, "inputs", filename)
	} else {
		filename = day + ".txt"
		path = filepath.Join(curr_dir, "days", day, "inputs", filename)
	}

	dat, err := os.ReadFile(path)
	check(err)

	return string(dat)
}
