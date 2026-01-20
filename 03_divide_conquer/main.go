// Package main demonstrates the Divide and Conquer strategy using Merge Sort.
//
// Real-World Use-Case:
// - Sorting massive datasets that don't fit in RAM (External Merge Sort).
// - Parallel processing (the "Divide" part makes it easy to split work across CPUs).
// - Organizing large-scale search indexes.
package main

import (
	"fmt"
	"math/rand"
	"time"
)

// MergeSort is our main Divide and Conquer function.
func MergeSort(arr []int) []int {
	// Base case: if the array has 0 or 1 element, it's already sorted.
	if len(arr) <= 1 {
		return arr
	}

	// 1. DIVIDE: Find the middle and split the array into two halves.
	mid := len(arr) / 2
	leftHalf := arr[:mid]
	rightHalf := arr[mid:]

	// 2. CONQUER: Recursively sort both halves.
	leftSorted := MergeSort(leftHalf)
	rightSorted := MergeSort(rightHalf)

	// 3. COMBINE: Merge the two sorted halves back together.
	return merge(leftSorted, rightSorted)
}

// merge is a helper function to combine two sorted slices into one.
func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	// Compare elements from both sides and pick the smaller one.
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	// Append any remaining elements.
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)

	return result
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("       Divide and Conquer: Merge Sort")
	fmt.Println("====================================================")

	// Generate a random unsorted array
	rand.Seed(time.Now().UnixNano())
	data := make([]int, 15)
	for i := range data {
		data[i] = rand.Intn(100)
	}

	fmt.Println("Unsorted Data:", data)

	start := time.Now()
	sortedData := MergeSort(data)
	duration := time.Since(start)

	fmt.Println("Sorted Data:  ", sortedData)
	fmt.Printf("\nTime Taken: %v\n", duration)
	fmt.Println("\n💡 Notice how the work was split into smaller and smaller pieces")
	fmt.Println("   until they were easy to handle, then combined back perfectly.")
}
