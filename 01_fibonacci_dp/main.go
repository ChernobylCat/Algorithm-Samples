// Package main demonstrates the difference between Exponential Complexity O(2^n)
// and Dynamic Programming O(n) using the Fibonacci sequence.
//
// Real-World Use-Case: Calculating Fibonacci is analogous to many problems
// where smaller subproblems overlap, such as:
// - Calculating compound interest over time
// - Analyzing population growth models
// - Pathfinding in DAGs (Directed Acyclic Graphs)
package main

import (
	"fmt"
	"time"
)

// --- APPROACH 1: Brute Force / Recursive (Exponential - O(2^n)) ---
// This is the naive approach. It's elegant but terribly slow for large n.
// Each call branches into two more calls, creating a massive tree of redundant work.
func fibRecursive(n int) int {
	if n <= 1 {
		return n
	}
	// Notice: fib(n-2) is calculated multiple times across different branches.
	return fibRecursive(n-1) + fibRecursive(n-2)
}

// --- APPROACH 2: Dynamic Programming with Memoization (O(n)) ---
// We use a map (cache) to store results of subproblems.
// If we've already calculated fib(k), we just look it up instead of recalculating.
var memo = make(map[int]int)

func fibMemo(n int) int {
	if n <= 1 {
		return n
	}
	// Check if the result is already in our cache
	if val, found := memo[n]; found {
		return val
	}
	// Calculate, store in cache, then return
	memo[n] = fibMemo(n-1) + fibMemo(n-2)
	return memo[n]
}

// --- APPROACH 3: Dynamic Programming with Tabulation (O(n), O(1) space) ---
// This is the most efficient. We build the solution from the bottom up,
// only keeping track of the last two numbers.
func fibTabulation(n int) int {
	if n <= 1 {
		return n
	}
	prev, curr := 0, 1
	for i := 2; i <= n; i++ {
		prev, curr = curr, prev+curr
	}
	return curr
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("  Fibonacci: Exponential vs Dynamic Programming")
	fmt.Println("====================================================")

	// --- Test 1: Small n (both are fast) ---
	n := 10
	fmt.Printf("\n--- Calculating Fibonacci(%d) ---\n", n)

	start := time.Now()
	result := fibRecursive(n)
	fmt.Printf("Recursive (O(2^n)): %d (took %v)\n", result, time.Since(start))

	start = time.Now()
	result = fibMemo(n)
	fmt.Printf("Memoization (O(n)): %d (took %v)\n", result, time.Since(start))

	start = time.Now()
	result = fibTabulation(n)
	fmt.Printf("Tabulation (O(n)):  %d (took %v)\n", result, time.Since(start))

	// --- Test 2: Larger n (Recursive becomes VERY slow) ---
	// WARNING: fibRecursive(45) can take over 5 seconds!
	n = 40
	fmt.Printf("\n--- Calculating Fibonacci(%d) ---\n", n)
	fmt.Println("(Recursive will be noticeably slow...)")

	start = time.Now()
	result = fibRecursive(n)
	fmt.Printf("Recursive (O(2^n)): %d (took %v) <-- SLOW!\n", result, time.Since(start))

	// Reset memo for a fair comparison
	memo = make(map[int]int)
	start = time.Now()
	result = fibMemo(n)
	fmt.Printf("Memoization (O(n)): %d (took %v)\n", result, time.Since(start))

	start = time.Now()
	result = fibTabulation(n)
	fmt.Printf("Tabulation (O(n)):  %d (took %v)\n", result, time.Since(start))

	// --- Test 3: Very large n (Only DP works) ---
	n = 90
	fmt.Printf("\n--- Calculating Fibonacci(%d) ---\n", n)
	fmt.Println("(Recursive would take centuries, so we skip it)")

	memo = make(map[int]int)
	start = time.Now()
	result = fibMemo(n)
	fmt.Printf("Memoization (O(n)): %d (took %v)\n", result, time.Since(start))

	start = time.Now()
	result = fibTabulation(n)
	fmt.Printf("Tabulation (O(n)):  %d (took %v)\n", result, time.Since(start))
}
