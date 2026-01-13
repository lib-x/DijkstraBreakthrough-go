package dijkstra

import (
	"fmt"
	"math"
	"time"
)

// TraditionalDijkstra implements the classic Dijkstra's shortest-path algorithm.
//
// This method implements the classic Dijkstra's algorithm using a priority queue
// (min-heap) to maintain vertices ordered by their current shortest distance estimate.
// This represents the state-of-the-art before the 2025 breakthrough.
//
// Algorithm Overview:
//  1. Initialize all distances to infinity except source (distance 0)
//  2. Add source vertex to priority queue
//  3. While queue is not empty:
//     - Extract vertex u with minimum distance
//     - Mark u as visited
//     - For each neighbor v of u: relax edge (u,v)
//
// Complexity Analysis:
//   - Time Complexity: O(m + n log n) with binary heap
//   - Space Complexity: O(n) for distance arrays and priority queue
//   - Sorting Operations: O(n log n) for vertex ordering by distance
//
// Key Characteristics:
//   - Greedy algorithm that makes locally optimal choices
//   - Processes vertices in order of increasing distance from source
//   - Requires non-negative edge weights for correctness
//   - Optimal for dense graphs where m ≈ n²
//
// Parameters:
//   - graph: the input graph (must have non-negative edge weights)
//   - source: the source vertex (must be valid vertex index)
//
// Returns:
//   - result object containing distances, predecessors, and timing information
//   - error if source vertex is invalid or graph contains negative weights
func TraditionalDijkstra(graph *Graph, source int) (*Result, error) {
	// Input validation
	if err := graph.validateVertex(source, "source"); err != nil {
		return nil, err
	}

	startTime := time.Now()

	numVertices := graph.Vertices()
	distances := make([]float64, numVertices)
	predecessors := make([]int, numVertices)
	visited := make([]bool, numVertices)

	// Initialize distances to infinity and predecessors to -1
	for i := 0; i < numVertices; i++ {
		distances[i] = math.Inf(1)
		predecessors[i] = -1
	}
	distances[source] = 0.0

	// Priority queue to store vertices by distance (min-heap)
	// This is the core of Dijkstra's algorithm and the source of O(n log n) overhead
	pq := NewPriorityQueue()
	pq.PushItem(source, 0.0)

	// Main algorithm loop - processes vertices in order of increasing distance
	for !pq.IsEmpty() {
		// Extract vertex with minimum distance - O(log n) operation
		currentVertex, _ := pq.PopItem()

		// Skip if already processed (can happen due to duplicate entries)
		if visited[currentVertex] {
			continue
		}

		// Mark current vertex as permanently settled
		visited[currentVertex] = true

		// Get neighbors of current vertex
		neighbors, err := graph.Neighbors(currentVertex)
		if err != nil {
			return nil, fmt.Errorf("error getting neighbors of vertex %d: %w", currentVertex, err)
		}

		// Relax all outgoing edges from current vertex
		for _, edge := range neighbors {
			neighborVertex := edge.To
			edgeWeight := edge.Weight

			// Verify non-negative edge weight
			if edgeWeight < 0 {
				return nil, fmt.Errorf("negative edge weight detected: %.2f from vertex %d to %d",
					edgeWeight, currentVertex, neighborVertex)
			}

			newDistance := distances[currentVertex] + edgeWeight

			// Relaxation step: update if we found a shorter path
			if newDistance < distances[neighborVertex] {
				distances[neighborVertex] = newDistance
				predecessors[neighborVertex] = currentVertex

				// Add neighbor to queue for future processing
				if !visited[neighborVertex] {
					pq.PushItem(neighborVertex, newDistance) // Another O(log n) operation
				}
			}
		}
	}

	executionTime := time.Since(startTime).Nanoseconds()
	return NewResult(distances, predecessors, executionTime, "Traditional Dijkstra")
}
