// Package main demonstrates the Traveling Salesman Problem (TSP) solved with:
// 1. Brute Force (O(n!)) - Trying all permutations
// 2. Nearest Neighbor Heuristic (O(n^2)) - Greedy approximation
//
// Real-World Use-Case:
// - Delivery route optimization (Gojek, Grab, FedEx)
// - Circuit board drilling (minimize drill head movement)
// - DNA sequencing (finding shortest superstring)
package main

import (
	"fmt"
	"math"
	"time"
)

// City represents a location with x, y coordinates
type City struct {
	Name string
	X, Y float64
}

// distance calculates Euclidean distance between two cities
func distance(a, b City) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// totalDistance calculates the total tour distance (returning to start)
func totalDistance(cities []City, route []int) float64 {
	total := 0.0
	for i := 0; i < len(route)-1; i++ {
		total += distance(cities[route[i]], cities[route[i+1]])
	}
	// Return to the starting city
	total += distance(cities[route[len(route)-1]], cities[route[0]])
	return total
}

// --- APPROACH 1: BRUTE FORCE (O(n!) - Factorial Complexity) ---
// Generates all permutations and finds the shortest route.
// This guarantees the OPTIMAL solution but is impossibly slow for n > 10.

func permute(arr []int, l int, result *[][]int) {
	if l == len(arr)-1 {
		cpy := make([]int, len(arr))
		copy(cpy, arr)
		*result = append(*result, cpy)
		return
	}
	for i := l; i < len(arr); i++ {
		arr[l], arr[i] = arr[i], arr[l]
		permute(arr, l+1, result)
		arr[l], arr[i] = arr[i], arr[l] // backtrack
	}
}

func tspBruteForce(cities []City) ([]int, float64) {
	n := len(cities)
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	var allRoutes [][]int
	permute(indices, 0, &allRoutes)

	bestRoute := allRoutes[0]
	bestDist := totalDistance(cities, bestRoute)

	for _, route := range allRoutes[1:] {
		d := totalDistance(cities, route)
		if d < bestDist {
			bestDist = d
			bestRoute = route
		}
	}
	return bestRoute, bestDist
}

// --- APPROACH 2: NEAREST NEIGHBOR HEURISTIC (O(n^2)) ---
// A greedy approach: from the current city, always go to the nearest unvisited city.
// This is FAST but does NOT guarantee the optimal solution.

func tspNearestNeighbor(cities []City) ([]int, float64) {
	n := len(cities)
	visited := make([]bool, n)
	route := make([]int, 0, n)

	// Start from city 0
	current := 0
	route = append(route, current)
	visited[current] = true

	for len(route) < n {
		nearestIdx := -1
		nearestDist := math.MaxFloat64

		for i := 0; i < n; i++ {
			if !visited[i] {
				d := distance(cities[current], cities[i])
				if d < nearestDist {
					nearestDist = d
					nearestIdx = i
				}
			}
		}

		route = append(route, nearestIdx)
		visited[nearestIdx] = true
		current = nearestIdx
	}

	return route, totalDistance(cities, route)
}

func printRoute(cities []City, route []int) string {
	result := ""
	for i, idx := range route {
		if i > 0 {
			result += " -> "
		}
		result += cities[idx].Name
	}
	result += " -> " + cities[route[0]].Name // Return to start
	return result
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("       TSP: Brute Force vs Nearest Neighbor")
	fmt.Println("====================================================")

	// Define cities (imagine these are delivery locations in a city)
	cities := []City{
		{"Warehouse", 0, 0},
		{"Customer A", 2, 4},
		{"Customer B", 5, 2},
		{"Customer C", 6, 6},
		{"Customer D", 8, 3},
		{"Customer E", 3, 7},
		{"Customer F", 1, 5},
		{"Customer G", 7, 1},
	}

	fmt.Printf("\n📍 %d locations to visit:\n", len(cities))
	for _, c := range cities {
		fmt.Printf("   - %s (%.0f, %.0f)\n", c.Name, c.X, c.Y)
	}

	// --- Brute Force (will be slow for n > 10) ---
	fmt.Println("\n--- Method 1: Brute Force (O(n!)) ---")
	start := time.Now()
	bfRoute, bfDist := tspBruteForce(cities)
	bfTime := time.Since(start)
	fmt.Printf("Best Route: %s\n", printRoute(cities, bfRoute))
	fmt.Printf("Total Distance: %.2f units\n", bfDist)
	fmt.Printf("Time Taken: %v\n", bfTime)
	fmt.Println("(This is the OPTIMAL solution)")

	// --- Nearest Neighbor Heuristic ---
	fmt.Println("\n--- Method 2: Nearest Neighbor Heuristic (O(n²)) ---")
	start = time.Now()
	nnRoute, nnDist := tspNearestNeighbor(cities)
	nnTime := time.Since(start)
	fmt.Printf("Best Route: %s\n", printRoute(cities, nnRoute))
	fmt.Printf("Total Distance: %.2f units\n", nnDist)
	fmt.Printf("Time Taken: %v\n", nnTime)

	// --- Comparison ---
	diff := ((nnDist - bfDist) / bfDist) * 100
	speedup := float64(bfTime) / float64(nnTime)
	fmt.Println("\n--- Summary ---")
	fmt.Printf("Heuristic is %.1fx faster\n", speedup)
	fmt.Printf("Heuristic route is %.1f%% longer than optimal\n", diff)
	fmt.Println("\n💡 For 8 cities, brute force is still manageable.")
	fmt.Println("   But with 15+ cities, it would take hours or days!")
	fmt.Println("   Heuristics give us 'good enough' answers instantly.")
}
