package main

import (
	"fmt"
	"os"
	"sudoku/piscine"
)

func main() {
	// Check if the correct number of arguments is provided
	// the program expects 9 arguements but os.Args[0] directs to the filename so we add one more
	//the 9 arguements represents 9 the 9 boxes we are supposed to fill
	if len(os.Args) != 10 {
		fmt.Println("Error: Expected 9 arguments for the Sudoku grid.")
		return
	}
	//Declare the 9x9 grid
	var grid [9][9]int

	// Iterate through the command-line arguments to fill the grid
	for i := 0; i < 9; i++ {
		// declare a variable row to store the current row of the Sudoku grid, which is obtained from the command-line arguments
		row := os.Args[i+1] // explain the os.args[i+1] part, we start from 1 because os.Args[0] is the filename
		//check if the row has exactly 9 characters
		if len(row) != 9 {
			fmt.Printf("Error: Row %d must have exactly 9 characters.\n", i+1)
			return
		}
		// Iterate through each character in the row and fill the grid
		for j := 0; j < 9; j++ {
			char := row[j]

			switch {
			// If the character is a dot, it represents an empty cell, so we set it to 0
			case char == '.':
				grid[i][j] = 0
			
			// if the character is a digit between '1' and '9', we convert it to an integer and fill the grid
			// we convert the character to an integer by subtracting '0' from the ASCII value of the character, which gives us the correct numeric value
			case char >= '1' && char <= '9':
				grid[i][j] = int(char - '0')
			// If the character is not a dot or a valid digit, we print an error message and exit
			default:
				fmt.Printf("Error: Invalid character '%c' in row %d.\n", char, i+1)
				return
			}
		}
	}

	// fmt.Println("Unsolved puzzle")
	// for i := 0; i < 9; i++ {
	// 	for j := 0; j < 9; j++ {
	// 		if grid[i][j] == 0 {
	// 			fmt.Print(".")
	// 		} else {
	// 			fmt.Print(grid[i][j])
	// 		}
	// 		if j < 8 {
	// 			fmt.Print(" ")
	// 		}
	// 	}
	// 	fmt.Println()
	// }

	// Call the Sudoku solver function and print the solved grid if a solution exists
	if piscine.SudokuSolver(&grid) {
		piscine.PrintSudoku(grid)
	} else {
		fmt.Println("Error: No solution exists for the provided Sudoku grid.")
	}
}
