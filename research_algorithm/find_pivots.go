package research_algorithm

import (
	dijkstra "github.com/lib-x/dijkstrabreakthrough-go"
)

// FindPivotsResult represents the result of FindPivots algorithm
type FindPivotsResult struct {
	Pivots  []int   // Pivot vertices P (|P| ≤ |W|/k)
	Visited []int   // All visited vertices W
	Forest  [][]int // Relaxation forest: forest[v] = children of v
	Parent  []int   // Parent pointers in forest (-1 for roots)
}

// FindPivots implements Algorithm 1 from the paper: Frontier Reduction
//
// This algorithm performs k Bellman-Ford relaxation steps from a source set,
// builds a forest of relaxation edges, and extracts pivot vertices (roots of
// large trees) that represent the frontier.
//
// Parameters:
//   - graph: The input graph
//   - sources: Set of source vertices S
//   - bound: Upper bound B on distances to consider
//   - k: Number of relaxation steps and pivot parameter
//   - distances: Global distance array (modified in place)
//
// Returns:
//   - FindPivotsResult containing:
//   - Pivots: Set P of pivot vertices with |P| ≤ |W|/k
//   - Visited: Set W of all visited vertices
//   - Forest: Adjacency list of relaxation forest
//   - Parent: Parent pointers in forest
//
// Key property: |P| ≤ |W|/k, achieving frontier reduction
//
// Time complexity: O(k·t) where t is total degree of vertices in W
func FindPivots(
	graph *dijkstra.Graph,
	sources []int,
	bound float64,
	k int,
	distances []float64,
) FindPivotsResult {
	n := graph.Vertices()

	// Initialize sets
	W := make(map[int]bool)          // All visited vertices
	Wprev := make(map[int]bool)      // Vertices in previous layer
	parent := make([]int, n)         // Parent in relaxation forest
	relaxedBy := make([]int, n)      // Which vertex relaxed this vertex
	forest := make([][]int, n)       // Children in forest
	for i := 0; i < n; i++ {
		parent[i] = -1
		relaxedBy[i] = -1
		forest[i] = []int{}
	}

	// Initialize W₀ with sources
	for _, s := range sources {
		W[s] = true
		Wprev[s] = true
	}

	// Perform k rounds of Bellman-Ford relaxations
	for round := 0; round < k; round++ {
		Wcurr := make(map[int]bool) // Vertices in current layer Wᵢ

		// Relax edges from vertices in previous layer
		for u := range Wprev {
			neighbors, _ := graph.Neighbors(u)
			for _, edge := range neighbors {
				v := edge.To
				newDist := distances[u] + edge.Weight

				// Check if this edge improves the distance
				if newDist < distances[v] {
					// Update distance
					oldParent := relaxedBy[v]
					distances[v] = newDist
					relaxedBy[v] = u

					// Update forest structure
					if oldParent != -1 && oldParent != u {
						// Remove v from old parent's children
						removeFromSlice(forest[oldParent], v)
					}
					if oldParent != u {
						// Add v to new parent's children
						forest[u] = append(forest[u], v)
						parent[v] = u
					}

					// Add to current layer if within bound
					if newDist < bound {
						Wcurr[v] = true
						W[v] = true
					}
				}
			}
		}

		// Update Wprev for next iteration
		Wprev = Wcurr

		// Early termination: if |W| > k|S|, return sources as pivots
		if len(W) > k*len(sources) {
			return FindPivotsResult{
				Pivots:  sources,
				Visited: mapKeysToSlice(W),
				Forest:  forest,
				Parent:  parent,
			}
		}
	}

	// Build list of all visited vertices
	visited := mapKeysToSlice(W)

	// Build forest and extract pivots
	pivots := extractPivots(forest, parent, visited, sources, k)

	return FindPivotsResult{
		Pivots:  pivots,
		Visited: visited,
		Forest:  forest,
		Parent:  parent,
	}
}

// extractPivots extracts pivot vertices from the relaxation forest
//
// A pivot is a root of a tree in the forest that has at least k vertices.
// This ensures |P| ≤ |W|/k.
//
// Parameters:
//   - forest: Adjacency list of relaxation forest
//   - parent: Parent pointers (-1 for roots)
//   - visited: All visited vertices W
//   - sources: Original source vertices
//   - k: Pivot parameter
//
// Returns: List of pivot vertices
func extractPivots(
	forest [][]int,
	parent []int,
	visited []int,
	sources []int,
	k int,
) []int {
	// Find all roots in the forest
	roots := make([]int, 0)
	isSource := make(map[int]bool)
	for _, s := range sources {
		isSource[s] = true
	}

	for _, v := range visited {
		// A root is a vertex with no parent or whose parent is itself
		if parent[v] == -1 || isSource[v] {
			roots = append(roots, v)
		}
	}

	// Count tree sizes for each root
	treeSizes := make(map[int]int)
	for _, root := range roots {
		size := countTreeSize(root, forest)
		treeSizes[root] = size
	}

	// Extract pivots: roots with tree size ≥ k
	pivots := make([]int, 0)
	for _, root := range roots {
		if treeSizes[root] >= k {
			pivots = append(pivots, root)
		}
	}

	// If no pivots found, return all roots (shouldn't happen in theory)
	if len(pivots) == 0 {
		return roots
	}

	return pivots
}

// countTreeSize counts the total number of vertices in a tree rooted at root
func countTreeSize(root int, forest [][]int) int {
	size := 1 // Count root itself
	for _, child := range forest[root] {
		size += countTreeSize(child, forest)
	}
	return size
}

// removeFromSlice removes a value from a slice (modifies in place)
func removeFromSlice(slice []int, value int) []int {
	for i, v := range slice {
		if v == value {
			// Remove by swapping with last element
			slice[i] = slice[len(slice)-1]
			return slice[:len(slice)-1]
		}
	}
	return slice
}

// mapKeysToSlice converts map keys to a slice
func mapKeysToSlice(m map[int]bool) []int {
	result := make([]int, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}

// FindPivotsWithStats is like FindPivots but also returns statistics
type FindPivotsStats struct {
	Result         FindPivotsResult
	RelaxationCount int     // Number of successful edge relaxations
	VisitedCount   int     // |W|
	PivotCount     int     // |P|
	ReductionRatio float64 // |P| / |W|
}

// FindPivotsDebug is a version of FindPivots that returns additional statistics
func FindPivotsDebug(
	graph *dijkstra.Graph,
	sources []int,
	bound float64,
	k int,
	distances []float64,
) FindPivotsStats {
	result := FindPivots(graph, sources, bound, k, distances)

	stats := FindPivotsStats{
		Result:         result,
		VisitedCount:   len(result.Visited),
		PivotCount:     len(result.Pivots),
		ReductionRatio: 0,
	}

	if len(result.Visited) > 0 {
		stats.ReductionRatio = float64(len(result.Pivots)) / float64(len(result.Visited))
	}

	return stats
}
