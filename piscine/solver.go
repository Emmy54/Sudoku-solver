package piscine

import "github.com/01-edu/z01"

func isValid(grid *[9][9]int, row, col, num int) bool {
	// Check if the number is already present in the same row or column
	for i := 0; i < 9; i++ {
		if grid[row][i] == num || grid[i][col] == num {
			return false
		}
	}
	//creating a 3x3 grid box
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3

	// for each 3x3 box we check if the number is already present in the box
	for i := startRow; i < startRow+3; i++ {
		for j := startCol; j < startCol+3; j++ {
			if grid[i][j] == num {
				return false
			}
		}
	}

	return true
}

// the SudokuSolver function uses backtracking to solve the Sudoku puzzle.
// it iterates through each cell in the grid, looking for an empty cell (represented by 0).
// when it finds an empty cell, it tries to fill it with numbers from 1 to 9, checking if the number is valid using the isValid function.
func SudokuSolver(grid *[9][9]int) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			// If the cell is empty (0), we try to fill it with numbers from 1 to 9.
			if grid[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if isValid(grid, row, col, num) {
						// If the number is valid, we place it in the cell and recursively call SudokuSolver to continue solving the rest of the grid.
						grid[row][col] = num
						if SudokuSolver(grid) {
							return true
						}
						// If the recursive call returns false, it means that placing the number did not lead to a solution, so we reset the cell to 0 (backtrack) and try the next number.
						grid[row][col] = 0
					}
				}
				// If no valid number can be placed in the cell, we return false to trigger backtracking.
				return false
			}
		}
	}
	return true
}


// this function is responsible for printing the solved Sudoku grid in a formatted manner. 
// It iterates through each cell of the grid and prints the numbers, separating them with spaces and newlines for better readability.
func PrintSudoku(grid [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(rune(grid[i][j] + '0'))
			if j != 8 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}

}
