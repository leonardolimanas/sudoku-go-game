package main

import (
	"math/rand"
)

// Board represents a 9x9 Sudoku board
type Board [9][9]int

// Difficulty levels
const (
	Easy   = "easy"
	Medium = "medium"
	Hard   = "hard"
)

// NewBoard creates a new empty board
func NewBoard() Board {
	return Board{}
}

// Generate creates a valid Sudoku puzzle with the specified difficulty
func Generate(difficulty string) (Board, Board) {
	// Start with a solved board
	solved := generateSolvedBoard()

	// Create puzzle by removing numbers based on difficulty
	puzzle := solved
	removeCount := getRemoveCount(difficulty)
	puzzle = removeNumbers(puzzle, removeCount)

	return puzzle, solved
}

// generateSolvedBoard creates a complete, valid Sudoku solution
func generateSolvedBoard() Board {
	board := NewBoard()

	// Fill diagonal 3x3 boxes first (they are independent)
	fillDiagonalBoxes(&board)

	// Fill remaining cells using backtracking
	solveSudoku(&board)

	return board
}

// fillDiagonalBoxes fills the three diagonal 3x3 boxes
func fillDiagonalBoxes(board *Board) {
	for box := 0; box < 9; box += 3 {
		fillBox(board, box, box)
	}
}

// fillBox fills a 3x3 box with random valid numbers
func fillBox(board *Board, row, col int) {
	used := make(map[int]bool)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			num := rand.Intn(9) + 1
			for used[num] {
				num = rand.Intn(9) + 1
			}
			board[row+i][col+j] = num
			used[num] = true
		}
	}
}

// solveSudoku solves the Sudoku using backtracking
func solveSudoku(board *Board) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				// Try numbers 1-9
				for num := 1; num <= 9; num++ {
					if isValidMove(board, row, col, num) {
						board[row][col] = num
						if solveSudoku(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

// isValidMove checks if placing a number at a position is valid
func isValidMove(board *Board, row, col, num int) bool {
	// Check row
	for c := 0; c < 9; c++ {
		if board[row][c] == num {
			return false
		}
	}

	// Check column
	for r := 0; r < 9; r++ {
		if board[r][col] == num {
			return false
		}
	}

	// Check 3x3 box
	boxRow := (row / 3) * 3
	boxCol := (col / 3) * 3
	for r := boxRow; r < boxRow+3; r++ {
		for c := boxCol; c < boxCol+3; c++ {
			if board[r][c] == num {
				return false
			}
		}
	}

	return true
}

// removeNumbers removes numbers from the board to create a puzzle
func removeNumbers(board Board, count int) Board {
	puzzle := board
	removed := 0

	for removed < count {
		row := rand.Intn(9)
		col := rand.Intn(9)

		if puzzle[row][col] != 0 {
			// Try removing this cell
			original := puzzle[row][col]
			puzzle[row][col] = 0

			// Check if puzzle still has unique solution
			if hasUniqueSolution(puzzle) {
				removed++
			} else {
				// Restore if removal would create multiple solutions
				puzzle[row][col] = original
			}
		}
	}

	return puzzle
}

// hasUniqueSolution checks if the puzzle has a unique solution
func hasUniqueSolution(board Board) bool {
	solutions := 0
	solveCount(&board, &solutions)
	return solutions == 1
}

// solveCount counts the number of solutions (limited to 2 for efficiency)
func solveCount(board *Board, count *int) bool {
	if *count >= 2 {
		return false
	}

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if isValidMove(board, row, col, num) {
						board[row][col] = num
						if solveCount(board, count) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	*count++
	return *count < 2
}

// getRemoveCount returns the number of cells to remove based on difficulty
func getRemoveCount(difficulty string) int {
	switch difficulty {
	case Easy:
		return 30
	case Medium:
		return 40
	case Hard:
		return 50
	default:
		return 35
	}
}

// ValidateMove checks if a move is valid
func ValidateMove(puzzle Board, row, col, num int) bool {
	if puzzle[row][col] != 0 {
		return false // Cell is not empty
	}
	return isValidMove(&puzzle, row, col, num)
}

// IsComplete checks if the board is completely filled and valid
func IsComplete(board Board) bool {
	// First check if all cells are filled
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				return false
			}
		}
	}

	// Then check if all numbers are valid (no conflicts)
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			current := board[row][col]
			board[row][col] = 0
			if !isValidMove(&board, row, col, current) {
				board[row][col] = current
				return false
			}
			board[row][col] = current
		}
	}
	return true
}
