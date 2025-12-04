package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func construct_imposter(pattern int) int {

	var spattern string = strconv.Itoa(pattern)

	imposter, atoi_err := strconv.Atoi(spattern + spattern)
	check(atoi_err)

	return imposter
}

func get_digit_len(digit int) int {
	var pattern string = strconv.Itoa(digit)
	return len(pattern)
}

func promote_digit(digit int) int {

	var pattern string = strconv.Itoa(digit)

	var new_pattern string = "10"
	for _ = range len(pattern) - 1 {
		new_pattern += "0"
	}

	new_digit, atoi_err := strconv.Atoi(new_pattern)
	check(atoi_err)

	return new_digit
}


func sum_repeats(l_bound int, u_bound int) int {
	var sum int = 0

	lb_len := get_digit_len(l_bound)
	ub_len := get_digit_len(u_bound)
	
	// If Both Bounds are Odd Lengthed No Patterns can be found
	if lb_len % 2 == 1 && ub_len % 2 == 1 {
		return 0
	}

	var start_digit int = l_bound

	// If the lower bound is odd it must be promoted to the next size
	if lb_len % 2 == 1 {
		start_digit = promote_digit(l_bound)
	}

	// Calculate the Upper Half of the Starting Digit to Search Over
	s_start_digit := strconv.Itoa(start_digit)

	ssd_len := len(s_start_digit) / 2

	init_pattern := s_start_digit[0:ssd_len]
	init_digit, atoi_err := strconv.Atoi(init_pattern)
	check(atoi_err)

	fmt.Println("Start Digit: ", start_digit, " Init Pattern: ", init_pattern)

	// Search over the Range
	var i int = init_digit
	var imposter int = construct_imposter(init_digit)

	for imposter <= u_bound {

		fmt.Println("Checking ", imposter, " ... ")

		if imposter >= l_bound && imposter <= u_bound {
			fmt.Println("Imposter Located! {", imposter, "}")
			sum += imposter
		}

		i++

		imposter = construct_imposter(i)
	}

	return sum
}

func part1(fpath string) {
	fmt.Println("Path: ", fpath)
	fdata, file_err := os.ReadFile(fpath)
	check(file_err)

	// Parse File Input into an Array
	id_ranges := strings.Split(string(fdata), ",")

	var sum int

	for _, id_range := range id_ranges {

		fmt.Println()

		bounds := strings.Split(string(id_range), "-")

		fmt.Println(bounds[0], "-", bounds[1])

		l_bound, atoi_err := strconv.Atoi(bounds[0])
		check(atoi_err)

		u_bound, atoi_err := strconv.Atoi(bounds[1])
		check(atoi_err)

		sum += sum_repeats(l_bound, u_bound)
	}

	fmt.Println()
	fmt.Println()
	fmt.Println("Sum: ", sum)

}