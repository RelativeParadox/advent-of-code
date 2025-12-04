package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func part1(fpath string) {
	
	fmt.Println("Path: ", fpath)

	fdata, file_err := os.ReadFile(fpath)
	check(file_err)

	// Parse File Input into an Array
	banks := strings.Split(strings.ReplaceAll(string(fdata), "\r\n", "\n"), "\n")

	// Parse banks into arrays
	var sum int
	
	for _, bank := range banks {

		var memory int = 0

		numbers := strings.Split(bank, "")

		for i := range len(numbers) {
			for j := range i {
				if i == j {
					continue
				}

				combo := numbers[j] + numbers[i]

				cnum, atoi_err := strconv.Atoi(combo)
				check(atoi_err)

				if cnum > memory {
					memory = cnum
				}

			}
		}

		fmt.Println("Winner Winner: ", memory)

		sum += memory

	}

	fmt.Println("Sum: ", sum)

}
