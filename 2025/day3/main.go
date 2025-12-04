package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func abs(input int) int {
	if input >= 0 {
		return input
	} else {
		return input * -1
	}
}

func main(){
	venv := os.Args[1:] // Capture Args

	if len(venv) < 2 {
		fmt.Println("Usage ./main.go \"Part Number\" \"input_file.txt\"")
		os.Exit(-1)
	}

	// Parse Args
	part_number, atoi_err := strconv.Atoi(venv[0])
	check(atoi_err)

	fpath := filepath.Join(venv[1])

	if part_number == 1 {
		part1(fpath)
	} else if part_number == 2 {
		part2(fpath)
	} else {
		fmt.Println("There are only 2 parts...")
		os.Exit(-1)
	}
}