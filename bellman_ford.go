package dijkstra

import (
	"fmt"
	"math"
	"time"
)

// BellmanFord implements the Bellman-Ford algorithm for shortest paths.
//
// This method implements the Bellman-Ford algorithm, which can handle graphs with
// negative edge weights and detect negative cycles. While slower than Dijkstra's
// algorithm for non-negative weights, it provides theoretical insights and serves
// as a baseline for comparison.
//
// Algorithm Overview:
//  1. Initialize distances with source having distance 0
//  2. Repeat (n-1) times:
//     - For each edge (u,v): try to relax the edge
//     - If d[u] + weight(u,v) < d[v], update d[v]
//  3. Check for negative cycles in one additional iteration
//
// Complexity Analysis:
//   - Time Complexity: O(mn) where m = edges, n = vertices
//   - Space Complexity: O(n) for distance and predecessor arrays
//   - Edge Relaxations: Exactly m relaxations per iteration
//
// Key Characteristics:
//   - Can handle negative edge weights (unlike Dijkstra)
//   - Detects negative cycles reachable from source
//   - Uses dynamic programming approach
//   - Guaranteed to find shortest paths in (n-1) iterations if no negative cycles
//
// Relationship to Breakthrough Algorithm:
// The new breakthrough algorithm incorporates Bellman-Ford style edge relaxation
// techniques in its hybrid approach, combining the robustness of Bellman-Ford
// with the efficiency improvements of cluster-based processing.
//
// Parameters:
//   - graph: the input graph (can have negative edge weights)
//   - source: the source vertex (must be valid vertex index)
//
// Returns:
//   - result object containing distances, predecessors, and timing information
//   - error if source vertex is invalid or a negative cycle is detected
func BellmanFord(graph *Graph, source int) (*Result, error) {
	// Input validation
	if err := graph.validateVertex(source, "source"); err != nil {
		return nil, err
	}

	startTime := time.Now()

	numVertices := graph.Vertices()
	distances := make([]float64, numVertices)
	predecessors := make([]int, numVertices)

	// Initialize distances to infinity and predecessors to -1
	for i := 0; i < numVertices; i++ {
		distances[i] = math.Inf(1)
		predecessors[i] = -1
	}
	distances[source] = 0.0

	// Main algorithm: relax all edges (n-1) times
	// This ensures shortest paths are found if no negative cycles exist
	for iteration := 0; iteration < numVertices-1; iteration++ {
		anyDistanceUpdated := false

		// Iterate through all vertices and their outgoing edges
		for currentVertex := 0; currentVertex < numVertices; currentVertex++ {
			// Skip vertices that are still unreachable
			if math.IsInf(distances[currentVertex], 1) {
				continue
			}

			// Get neighbors of current vertex
			neighbors, err := graph.Neighbors(currentVertex)
			if err != nil {
				return nil, fmt.Errorf("error getting neighbors of vertex %d: %w", currentVertex, err)
			}

			// Relax all outgoing edges from current vertex
			for _, edge := range neighbors {
				neighborVertex := edge.To
				edgeWeight := edge.Weight
				newDistance := distances[currentVertex] + edgeWeight

				// Bellman-Ford relaxation step
				if newDistance < distances[neighborVertex] {
					distances[neighborVertex] = newDistance
					predecessors[neighborVertex] = currentVertex
					anyDistanceUpdated = true
				}
			}
		}

		// Early termination optimization: if no distances were updated,
		// all shortest paths have been found
		if !anyDistanceUpdated {
			if numVertices <= 100 {
				fmt.Printf("DEBUG: Bellman-Ford converged early at iteration %d\n", iteration+1)
			}
			break
		}
	}

	// Negative cycle detection: run one more iteration
	// If any distance can still be reduced, a negative cycle exists
	for currentVertex := 0; currentVertex < numVertices; currentVertex++ {
		if math.IsInf(distances[currentVertex], 1) {
			continue
		}

		neighbors, err := graph.Neighbors(currentVertex)
		if err != nil {
			return nil, fmt.Errorf("error getting neighbors of vertex %d: %w", currentVertex, err)
		}

		for _, edge := range neighbors {
			neighborVertex := edge.To
			edgeWeight := edge.Weight
			newDistance := distances[currentVertex] + edgeWeight

			if newDistance < distances[neighborVertex] {
				return nil, fmt.Errorf("negative cycle detected involving vertices %d and %d",
					currentVertex, neighborVertex)
			}
		}
	}

	executionTime := time.Since(startTime).Nanoseconds()
	return NewResult(distances, predecessors, executionTime, "Bellman-Ford Algorithm")
}
