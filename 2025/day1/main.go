package main

// Usage ./exe start_pos "input_file.txt"

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func main() {
	venv := os.Args[1:] // Capture Args

	if len(venv) < 2 {
		fmt.Println("Usage ./main.go start_pos \"input_file.txt\"")
		os.Exit(-1)
	}

	// Setup Args
	start_pos, atoi_err := strconv.Atoi(venv[0])
	fmt.Println("Start Pos: ", start_pos)
	check(atoi_err)

	fpath := filepath.Join(venv[1])
	fmt.Println("Path: ", fpath)
	fdata, file_err := os.ReadFile(fpath)
	check(file_err)

	// Parse File Input into an Array
	tokens := strings.Split(strings.ReplaceAll(string(fdata), "\r\n", "\n"), "\n")

	var counts []int
	for _, token := range tokens {
		number, atoi_err := strconv.Atoi(token[1:])
		check(atoi_err)

		if token[0] == 'R' {
			counts = append(counts, number)
		} else {
			counts = append(counts, -number)
		}
	}
	fmt.Println("Extracted Counts: ", counts)

	// run loop
	var zcount int = 0
	var cpos int = start_pos
	for _, count := range counts {

		ozcount := zcount
		npos := cpos + count

		if cpos > 0 && npos <= 0 {
			if abs(count) >= 100{
				zcount += (abs(count) / 100.0)
			} else {
				zcount++
			}
		}

		if cpos < 100 && npos > 100 {
			if abs(count) >= 100{
				zcount += (abs(count) / 100.0)
			} else {
				zcount++
			}
		}
		
		if npos < 0 {
			npos = (npos % 100) + 100
		}

		if npos >= 100 {
			npos = npos % 100
		}

		if npos == 0 {
			zcount++
		}

		fmt.Println("Mathe: ", cpos, " + ", count, " = ", npos, " Count Delta: ", zcount - ozcount)

		cpos = npos
	}

	// return number of zeros
	fmt.Println("Zero Count: ", zcount)

}
