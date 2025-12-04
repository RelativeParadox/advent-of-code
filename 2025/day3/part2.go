package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func part2(fpath string) {
	
	fmt.Println("Path: ", fpath)
	fdata, file_err := os.ReadFile(fpath)
	check(file_err)

	// Parse File Input into an Array
	banks := strings.Split(strings.ReplaceAll(string(fdata), "\r\n", "\n"), "\n")

	// Parse banks into arrays
	var sum int

	for b, bank := range banks {

		fmt.Println("Bank ", b)
		numbers := strings.Split(bank, "")

		var final string
		var offset int = 0

		for j := range 12 {
			var largest int = 0
			var larpos int = 0
			
			for i := range len(numbers) - (11 - j) - offset {

				cnum, atoi_err := strconv.Atoi(numbers[i + offset])
				check(atoi_err)

				if cnum > largest {
					largest = cnum
					larpos = i + offset
				}

			}

			//fmt.Println("Largest Number is: ", largest)

			final = final + strconv.Itoa(largest)

			offset = larpos + 1
		}
	
		fmt.Println("Winner Winner: ", final)

		final_number, atoi_err := strconv.Atoi(final)
		check(atoi_err)

		sum += final_number

	}

	fmt.Println("Sum: ", sum)

}
