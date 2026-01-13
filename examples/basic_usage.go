package main

import (
	"fmt"
	"log"

	"github.com/lib-x/dijkstrabreakthrough-go"
)

// This example demonstrates basic usage of the shortest-path algorithms.
func main() {
	// Example 1: Create a small custom graph
	fmt.Println("=== Example 1: Custom Graph ===")
	graph, err := dijkstra.NewGraph(5)
	if err != nil {
		log.Fatal(err)
	}

	// Add edges: 0 -> 1 (weight 4), 0 -> 2 (weight 1)
	_ = graph.AddEdge(0, 1, 4.0)
	_ = graph.AddEdge(0, 2, 1.0)
	_ = graph.AddEdge(1, 3, 1.0)
	_ = graph.AddEdge(2, 1, 2.0)
	_ = graph.AddEdge(2, 3, 5.0)
	_ = graph.AddEdge(3, 4, 3.0)

	fmt.Printf("Created graph with %d vertices and %d edges\n", graph.Vertices(), graph.EdgeCount())

	// Run Dijkstra's algorithm from vertex 0
	result, err := dijkstra.TraditionalDijkstra(graph, 0)
	if err != nil {
		log.Fatal(err)
	}

	// Print results
	result.PrintResults(0)

	// Get path to vertex 4
	path, _ := result.Path(4)
	fmt.Printf("Path from 0 to 4: %v\n", path)
	fmt.Printf("Distance: %.2f\n\n", result.Distances[4])

	// Example 2: Generate test graphs and compare algorithms
	fmt.Println("=== Example 2: Sparse Graph (100 vertices) ===")
	testGraph, err := dijkstra.NewTestGraph("sparse", 100)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Generated sparse graph: %d vertices, %d edges\n",
		testGraph.Vertices(), testGraph.EdgeCount())

	// Run all three algorithms
	dijkstraResult, _ := dijkstra.TraditionalDijkstra(testGraph, 0)
	breakthroughResult, _ := dijkstra.BreakthroughAlgorithm(testGraph, 0)
	bellmanResult, _ := dijkstra.BellmanFord(testGraph, 0)

	// Compare performance
	fmt.Println("\nPerformance Comparison:")
	fmt.Printf("  Dijkstra:      %.3f ms\n", dijkstraResult.ExecutionTimeMillis())
	fmt.Printf("  Breakthrough:  %.3f ms  (%.2fx speedup)\n",
		breakthroughResult.ExecutionTimeMillis(),
		dijkstraResult.ExecutionTimeMillis() / breakthroughResult.ExecutionTimeMillis())
	fmt.Printf("  Bellman-Ford:  %.3f ms\n", bellmanResult.ExecutionTimeMillis())

	// Verify all algorithms produce the same results
	fmt.Println("\nVerifying correctness...")
	if dijkstra.VerifyResults(dijkstraResult, breakthroughResult, bellmanResult) {
		fmt.Println("✅ All algorithms produced identical results!")
	}

	// Example 3: Analyze complexity
	fmt.Println("\n=== Example 3: Complexity Analysis ===")
	dijkstra.AnalyzeComplexity(testGraph.Vertices(), testGraph.EdgeCount())

	// Example 4: Path reconstruction
	fmt.Println("\n=== Example 4: Path Reconstruction ===")
	smallGraph, _ := dijkstra.NewTestGraph("path", 10)
	pathResult, _ := dijkstra.TraditionalDijkstra(smallGraph, 0)

	for target := 5; target < 10; target++ {
		path, _ := pathResult.Path(target)
		fmt.Printf("Path to vertex %d: %v (distance: %.2f)\n",
			target, path, pathResult.Distances[target])
	}

	// Example 5: Check graph properties
	fmt.Println("\n=== Example 5: Graph Properties ===")
	denseGraph, _ := dijkstra.NewTestGraph("dense", 50)
	fmt.Printf("Dense graph properties:\n")
	fmt.Printf("  Vertices: %d\n", denseGraph.Vertices())
	fmt.Printf("  Edges: %d\n", denseGraph.EdgeCount())
	fmt.Printf("  Density: %.3f\n", denseGraph.Density())
	fmt.Printf("  Connected: %v\n", denseGraph.IsConnected())
	fmt.Printf("  Has negative weights: %v\n", denseGraph.HasNegativeWeights())
	fmt.Printf("  Max weight: %.2f\n", denseGraph.MaxWeight())
	fmt.Printf("  Min weight: %.2f\n", denseGraph.MinWeight())
}
