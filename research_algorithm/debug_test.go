package research_algorithm

import (
	"fmt"
	"math"
	"testing"

	dijkstra "github.com/lib-x/dijkstrabreakthrough-go"
)

// Debug test with verbose output
func TestBMSSPDebug(t *testing.T) {
	// Create a very simple path graph: 0 -> 1 -> 2
	graph, _ := dijkstra.NewGraph(3)
	graph.AddEdge(0, 1, 1.0)
	graph.AddEdge(1, 2, 1.0)

	// Initialize distances
	distances := make([]float64, 3)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	// Compute parameters
	n := 3
	k := computeK(n)
	tParam := computeT(n)
	l := computeMaxLevel(n, tParam)

	fmt.Printf("\n=== Debug Simple Path Graph ===\n")
	fmt.Printf("Graph: 0->1->2 (weights 1.0)\n")
	fmt.Printf("Parameters: n=%d, k=%d, t=%d, max_level=%d\n\n", n, k, tParam, l)

	// Run BMSSP with verbose output
	state := &BMSSPState{
		Level:          l,
		Bound:          math.Inf(1),
		Sources:        []int{0},
		Graph:          graph,
		Distances:      distances,
		K:              k,
		T:              tParam,
		Verbose:        true,
		RecursionDepth: 0,
	}
	result := BMSSP(state)

	fmt.Printf("\n=== Final Results ===\n")
	fmt.Printf("Completed vertices: %v\n", result.Completed)
	fmt.Printf("Final bound: %.2f\n", result.Bound)
	fmt.Printf("Distances: %v\n", distances)

	// Check distances
	for i := 0; i < 3; i++ {
		expected := float64(i)
		if math.Abs(distances[i]-expected) > 1e-9 {
			t.Errorf("vertex %d: expected distance %.2f, got %.2f", i, expected, distances[i])
		}
	}
}

// Debug test for longer path
func TestBMSSPDebugLongPath(t *testing.T) {
	// Create path graph: 0 -> 1 -> ... -> 7
	graph, _ := dijkstra.NewGraph(8)
	for i := 0; i < 7; i++ {
		graph.AddEdge(i, i+1, 1.0)
	}

	// Initialize distances
	distances := make([]float64, 8)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	// Compute parameters
	n := 8
	k := computeK(n)
	tParam := computeT(n)
	l := computeMaxLevel(n, tParam)

	fmt.Printf("\n=== Debug Long Path Graph (n=8) ===\n")
	fmt.Printf("Graph: 0->1->...->7 (weights 1.0)\n")
	fmt.Printf("Parameters: n=%d, k=%d, t=%d, max_level=%d\n", n, k, tParam, l)
	fmt.Printf("Expected maxVertices at level %d: %d * 2^(%d*%d) = %d\n\n",
		l, k, l, tParam, k*(1<<uint(l*tParam)))

	// Run BMSSP with verbose output
	state := &BMSSPState{
		Level:          l,
		Bound:          math.Inf(1),
		Sources:        []int{0},
		Graph:          graph,
		Distances:      distances,
		K:              k,
		T:              tParam,
		Verbose:        true,
		RecursionDepth: 0,
	}
	result := BMSSP(state)

	fmt.Printf("\n=== Final Results ===\n")
	fmt.Printf("Completed vertices: %v\n", result.Completed)
	fmt.Printf("Final bound: %.2f\n", result.Bound)
	fmt.Printf("Distances: ")
	for i := 0; i < 8; i++ {
		if math.IsInf(distances[i], 1) {
			fmt.Printf("[%d]=+Inf ", i)
		} else {
			fmt.Printf("[%d]=%.0f ", i, distances[i])
		}
	}
	fmt.Printf("\n")

	// Check distances
	failed := false
	for i := 0; i < 8; i++ {
		expected := float64(i)
		if math.Abs(distances[i]-expected) > 1e-9 {
			t.Errorf("vertex %d: expected distance %.2f, got %.2f", i, expected, distances[i])
			failed = true
		}
	}

	if !failed {
		t.Logf("All vertices reached correctly!")
	}
}

// Test BaseCase directly with simple graph
func TestBaseCaseSimple(t *testing.T) {
	// Create simple path: 0 -> 1 -> 2
	graph, _ := dijkstra.NewGraph(3)
	graph.AddEdge(0, 1, 1.0)
	graph.AddEdge(1, 2, 1.0)

	distances := make([]float64, 3)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	fmt.Printf("\n=== BaseCase Simple Test ===\n")
	result := BaseCase(graph, 0, math.Inf(1), 10, distances)

	fmt.Printf("Completed: %v\n", result.Completed)
	fmt.Printf("Distances: %v\n", distances)

	// All vertices should be reachable
	for i := 0; i < 3; i++ {
		if math.IsInf(distances[i], 1) {
			t.Errorf("vertex %d should be reachable", i)
		}
	}
}

// Test FindPivots with simple graph
func TestFindPivotsSimple(t *testing.T) {
	// Create simple path: 0 -> 1 -> 2 -> 3
	graph, _ := dijkstra.NewGraph(4)
	graph.AddEdge(0, 1, 1.0)
	graph.AddEdge(1, 2, 1.0)
	graph.AddEdge(2, 3, 1.0)

	distances := make([]float64, 4)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	fmt.Printf("\n=== FindPivots Simple Test ===\n")
	result := FindPivots(graph, []int{0}, math.Inf(1), 2, distances)

	fmt.Printf("Pivots: %v\n", result.Pivots)
	fmt.Printf("Visited: %v\n", result.Visited)
	fmt.Printf("Distances after FindPivots: %v\n", distances)

	// Check that at least vertex 1 is visited
	found := false
	for _, v := range result.Visited {
		if v == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("vertex 1 should be in visited set")
	}
}
