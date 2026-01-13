// Package dijkstra implements breakthrough shortest-path algorithms including
// the revolutionary O(m log^(2/3) n) algorithm that breaks the 41-year sorting barrier.
//
// This package provides three shortest-path algorithms:
//   - Traditional Dijkstra's Algorithm: O(m + n log n) time complexity
//   - Breakthrough Algorithm: O(m log^(2/3) n) time complexity
//   - Bellman-Ford Algorithm: O(mn) time complexity
//
// The breakthrough algorithm, based on research from Tsinghua University (STOC 2025),
// achieves better asymptotic complexity than traditional approaches on sparse graphs.
//
// Citation:
//
//	Paper: "Breaking the Sorting Barrier for Directed Single-Source Shortest Paths"
//	Authors: Ran Duan, Jiayi Mao, Xiao Mao, Xinkai Shu, Longhui Yin
//	Conference: STOC 2025 (Best Paper Award)
//	ArXiv: https://arxiv.org/abs/2504.17033
package dijkstra

import (
	"fmt"
	"math"
)

// Edge represents a directed edge in the graph with a destination vertex and weight.
//
// The edge weight must be non-negative for Dijkstra's algorithm and the breakthrough
// algorithm to work correctly. Bellman-Ford can handle negative weights.
type Edge struct {
	To     int     // destination vertex
	Weight float64 // edge weight (must be non-negative for Dijkstra)
}

// NewEdge creates a new edge with validation.
// Returns an error if the weight is negative.
func NewEdge(to int, weight float64) (Edge, error) {
	if weight < 0 {
		return Edge{}, fmt.Errorf("edge weight must be non-negative: %.2f", weight)
	}
	return Edge{To: to, Weight: weight}, nil
}

// String returns a string representation of the edge.
func (e Edge) String() string {
	return fmt.Sprintf("Edge(to=%d, weight=%.2f)", e.To, e.Weight)
}

// Graph represents a directed graph using adjacency list representation.
//
// This implementation provides an efficient representation for sparse graphs
// commonly used in shortest-path algorithms. The graph supports directed edges
// with non-negative weights (for most algorithms) and provides O(1) vertex
// neighbor access.
//
// Performance Characteristics:
//   - Space complexity: O(n + m) where n = vertices, m = edges
//   - Edge addition: O(1) amortized
//   - Neighbor iteration: O(degree(v)) for vertex v
type Graph struct {
	vertices int       // number of vertices
	adjList  [][]Edge  // adjacency list: adjList[i] contains edges from vertex i
}

// NewGraph creates a new graph with the specified number of vertices.
// Returns an error if the number of vertices is not positive.
func NewGraph(vertices int) (*Graph, error) {
	if vertices <= 0 {
		return nil, fmt.Errorf("number of vertices must be positive: %d", vertices)
	}

	adjList := make([][]Edge, vertices)
	for i := range adjList {
		adjList[i] = make([]Edge, 0)
	}

	return &Graph{
		vertices: vertices,
		adjList:  adjList,
	}, nil
}

// AddEdge adds a directed edge from one vertex to another with the specified weight.
//
// This method adds an edge from the source vertex to the destination vertex.
// For undirected graphs, call this method twice with swapped parameters.
//
// Returns an error if:
//   - Source or destination vertex is invalid
//   - Edge weight is negative
func (g *Graph) AddEdge(from, to int, weight float64) error {
	if err := g.validateVertex(from, "source"); err != nil {
		return err
	}
	if err := g.validateVertex(to, "destination"); err != nil {
		return err
	}
	if weight < 0 {
		return fmt.Errorf("edge weight must be non-negative: %.2f from vertex %d to %d",
			weight, from, to)
	}

	g.adjList[from] = append(g.adjList[from], Edge{To: to, Weight: weight})
	return nil
}

// Neighbors returns the outgoing edges from the specified vertex.
// Returns an error if the vertex is invalid.
func (g *Graph) Neighbors(vertex int) ([]Edge, error) {
	if err := g.validateVertex(vertex, "vertex"); err != nil {
		return nil, err
	}
	return g.adjList[vertex], nil
}

// Vertices returns the number of vertices in the graph.
func (g *Graph) Vertices() int {
	return g.vertices
}

// EdgeCount counts and returns the total number of edges in the graph.
func (g *Graph) EdgeCount() int {
	count := 0
	for i := 0; i < g.vertices; i++ {
		count += len(g.adjList[i])
	}
	return count
}

// validateVertex checks if a vertex index is within valid bounds.
func (g *Graph) validateVertex(vertex int, name string) error {
	if vertex < 0 || vertex >= g.vertices {
		return fmt.Errorf("invalid %s vertex: %d (must be 0 ≤ vertex < %d)",
			name, vertex, g.vertices)
	}
	return nil
}

// String returns a string representation of the graph showing its structure.
func (g *Graph) String() string {
	result := fmt.Sprintf("Graph[vertices=%d, edges=%d]\n", g.vertices, g.EdgeCount())

	// Limit output for readability
	limit := g.vertices
	if limit > 10 {
		limit = 10
	}

	for i := 0; i < limit; i++ {
		result += fmt.Sprintf("  Vertex %d: %v\n", i, g.adjList[i])
	}

	if g.vertices > 10 {
		result += "  ... (output truncated)\n"
	}

	return result
}

// Density returns the edge density of the graph (edges / max_possible_edges).
func (g *Graph) Density() float64 {
	if g.vertices <= 1 {
		return 0
	}
	maxEdges := g.vertices * (g.vertices - 1)
	return float64(g.EdgeCount()) / float64(maxEdges)
}

// IsConnected performs a simple BFS to check if the graph is connected from vertex 0.
// Note: This checks if all vertices are reachable from vertex 0 in a directed graph.
func (g *Graph) IsConnected() bool {
	if g.vertices == 0 {
		return true
	}

	visited := make([]bool, g.vertices)
	queue := []int{0}
	visited[0] = true
	count := 1

	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]

		neighbors, _ := g.Neighbors(vertex)
		for _, edge := range neighbors {
			if !visited[edge.To] {
				visited[edge.To] = true
				count++
				queue = append(queue, edge.To)
			}
		}
	}

	return count == g.vertices
}

// HasNegativeWeights checks if the graph contains any negative edge weights.
// Returns true if at least one negative weight is found.
func (g *Graph) HasNegativeWeights() bool {
	for v := 0; v < g.vertices; v++ {
		for _, edge := range g.adjList[v] {
			if edge.Weight < 0 {
				return true
			}
		}
	}
	return false
}

// MaxWeight returns the maximum edge weight in the graph.
// Returns 0 if the graph has no edges.
func (g *Graph) MaxWeight() float64 {
	maxWeight := 0.0
	for v := 0; v < g.vertices; v++ {
		for _, edge := range g.adjList[v] {
			if edge.Weight > maxWeight {
				maxWeight = edge.Weight
			}
		}
	}
	return maxWeight
}

// MinWeight returns the minimum edge weight in the graph.
// Returns infinity if the graph has no edges.
func (g *Graph) MinWeight() float64 {
	minWeight := math.Inf(1)
	hasEdges := false

	for v := 0; v < g.vertices; v++ {
		for _, edge := range g.adjList[v] {
			hasEdges = true
			if edge.Weight < minWeight {
				minWeight = edge.Weight
			}
		}
	}

	if !hasEdges {
		return math.Inf(1)
	}
	return minWeight
}
