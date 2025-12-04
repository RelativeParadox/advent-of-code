package main

import (
	"fmt"
	"os"
	"strings"
)

func check_pos(grid [][]int, x_size int, y_size int, x int, y int) int {

	var rolls int = 0

	//+x, y
	if (x+1) >= 0 && (x+1) < x_size && (y) >= 0 && (y) < y_size {
		if grid[y][x+1] == 1 {
			rolls++
		}
	}

	//-x, y
	if (x-1) >= 0 && (x-1) < x_size && (y) >= 0 && (y) < y_size {
		if grid[y][x-1] == 1 {
			rolls++
		}
	}

	//x, +y
	if (x) >= 0 && (x) < x_size && (y+1) >= 0 && (y+1) < y_size {
		if grid[y+1][x] == 1 {
			rolls++
		}
	}

	//x, -y
	if (x) >= 0 && (x) < x_size && (y-1) >= 0 && (y-1) < y_size {
		if grid[y-1][x] == 1 {
			rolls++
		}
	}

	//+x, +y
	if (x+1) >= 0 && (x+1) < x_size && (y+1) >= 0 && (y+1) < y_size {
		if grid[y+1][x+1] == 1 {
			rolls++
		}
	}

	//-x, -y
	if (x-1) >= 0 && (x-1) < x_size && (y-1) >= 0 && (y-1) < y_size {
		if grid[y-1][x-1] == 1 {
			rolls++
		}
	}

	//+x, -y
	if (x+1) >= 0 && (x+1) < x_size && (y-1) >= 0 && (y-1) < y_size {
		if grid[y-1][x+1] == 1 {
			rolls++
		}
	}

	//-x, +y
	if (x-1) >= 0 && (x-1) < x_size && (y+1) >= 0 && (y+1) < y_size {
		if grid[y+1][x-1] == 1 {
			rolls++
		}
	}

	return rolls
}

func part1(fpath string) {

	fmt.Println("Path: ", fpath)

	fdata, file_err := os.ReadFile(fpath)
	check(file_err)

	// Parse File Input into an Array
	banks := strings.Split(strings.ReplaceAll(string(fdata), "\r\n", "\n"), "\n")

	var x int = len(banks[0])
	var y int = len(banks)

	// Init Grid to Zeros
	var grid [][]int
	for j := range y {
		grid = append(grid, []int{})
		for range x {
			grid[j] = append(grid[j], 0)
		}
	}

	// Load Grid with Data
	for j, bank := range banks {

		letters := strings.Split(bank, "")

		for i, letter := range letters {

			if letter == "@" {
				grid[j][i] = 1
			} else if letter == "." {
				grid[j][i] = 0
			}
		}
	}

	// Print Grid
	for j := range y {
		fmt.Println(grid[j])
	}

	var sum int = 0

	for j := range y {
		for i := range x {
			if grid[j][i] == 1 {
				rolls := check_pos(grid, x, y, i, j)
				fmt.Print(rolls)

				if rolls < 4 {
					sum++
				}
			}
		}
		fmt.Println()
	}

	fmt.Println(sum)

}
