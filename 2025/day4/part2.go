package main

import (
	"fmt"
	"os"
	"strings"
)

func remove_rolls(grid [][]int, x int, y int) (int, [][]int){ // Returns the number of rolls removed

	// Copy Grid State to a Frozen snapshot
	var snapshot [][]int
	for j := range y {
		snapshot = append(snapshot, []int{})
		for range x {
			snapshot[j] = append(snapshot[j], 0)
		}
	}

	for j := range y {
		for i := range x {
			snapshot[j][i] = grid[j][i]
		}
	}


	var sum int = 0

	for j := range y {
		for i := range x {
			if snapshot[j][i] == 1 {
				rolls := check_pos(snapshot, x, y, i, j)

				if rolls < 4 {
					sum++
					grid[j][i] = 0
				}
			}
		}
	}

	fmt.Println(sum)

	return sum, grid
}

func part2(fpath string) {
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

	
	removed, grid := remove_rolls(grid, x, y)
	var sum int = removed
	
	for removed > 0 {
		removed, grid = remove_rolls(grid, x, y)
		sum += removed
	}
	
	fmt.Println("Removed: ", sum)

}