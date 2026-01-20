// Package main demonstrates the Backtracking strategy using the N-Queens Problem.
//
// Scenario: Place N queens on an NxN chessboard so that no two queens 
// threaten each other (no same row, column, or diagonal).
//
// Real-World Use-Case:
// - Solving Sudoku or Crossword puzzles.
// - Resource allocation and scheduling.
// - Genetic sequencing alignment.
package main

import (
	"fmt"
	"math"
	"time"
)

// Board size
const N = 8

// solveNQueens starts the backtracking process.
func solveNQueens() {
	board := make([][]int, N)
	for i := range board {
		board[i] = make([]int, N)
	}

	start := time.Now()
	if !solve(board, 0) {
		fmt.Println("No solution found!")
		return
	}
	duration := time.Since(start)

	printBoard(board)
	fmt.Printf("\nTime Taken: %v\n", duration)
}

// solve is the recursive backtracking function.
func solve(board [][]int, col int) bool {
	// Base Case: If all queens are placed, we're done!
	if col >= N {
		return true
	}

	// Try placing a queen in each row of the current column.
	for row := 0; row < N; row++ {
		if isSafe(board, row, col) {
			// Place the queen
			board[row][col] = 1

			// RECURSION: Try to place the rest of the queens.
			if solve(board, col+1) {
				return true
			}

			// BACKTRACK: If placing queen at [row][col] doesn't lead to a solution,
			// remove the queen and try the next row.
			board[row][col] = 0
		}
	}

	return false
}

// isSafe checks if it's okay to place a queen at [row][col].
func isSafe(board [][]int, row, col int) bool {
	// Check this row on the left side
	for i := 0; i < col; i++ {
		if board[row][i] == 1 {
			return false
		}
	}

	// Check upper diagonal on left side
	for i, j := row, col; i >= 0 && j >= 0; i, j = i-1, j-1 {
		if board[i][j] == 1 {
			return false
		}
	}

	// Check lower diagonal on left side
	for i, j := row, col; j >= 0 && i < N; i, j = i+1, j-1 {
		if board[i][j] == 1 {
			return false
		}
	}

	return true
}

func printBoard(board [][]int) {
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			if board[i][j] == 1 {
				fmt.Print(" Q ")
			} else {
				fmt.Print(" . ")
			}
		}
		fmt.Println()
	}
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("           Backtracking: N-Queens Problem")
	fmt.Println("====================================================")
	fmt.Printf("Solving for an %dx%d board...\n\n", N, N)

	solveNQueens()

	fmt.Println("\n💡 Unlike Brute Force, Backtracking 'undoes' its mistakes.")
	fmt.Println("   If it hits a dead end, it goes back and tries a different path.")
}
