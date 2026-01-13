package dijkstra

import (
	"fmt"
	"math"
	"strings"
)

// Result encapsulates the results of a shortest-path algorithm execution.
//
// This struct stores the computed shortest distances, predecessor information
// for path reconstruction, execution timing, and algorithm identification.
// It provides methods for result analysis and formatted output.
//
// Usage Example:
//
//	result := TraditionalDijkstra(graph, source)
//	result.PrintResults(source)
//
//	// Access shortest distance to vertex 5
//	distance := result.Distances[5]
//
//	// Reconstruct path to vertex 5
//	path := result.Path(5)
type Result struct {
	// Distances[i] = shortest distance from source to vertex i.
	// Value is math.Inf(1) if vertex i is unreachable.
	Distances []float64

	// Predecessors[i] = previous vertex on shortest path to vertex i.
	// Value is -1 if vertex i has no predecessor (unreachable or is source).
	Predecessors []int

	// ExecutionTime stores the algorithm execution duration in nanoseconds.
	ExecutionTimeNanos int64

	// AlgorithmName is the human-readable name of the algorithm used.
	AlgorithmName string
}

// NewResult creates a new Result with the specified data.
// Returns an error if the distances and predecessors arrays have different lengths.
func NewResult(distances []float64, predecessors []int, executionTime int64, algorithmName string) (*Result, error) {
	if len(distances) != len(predecessors) {
		return nil, fmt.Errorf("distance and predecessor arrays must have the same length: %d != %d",
			len(distances), len(predecessors))
	}

	// Create defensive copies
	distCopy := make([]float64, len(distances))
	predCopy := make([]int, len(predecessors))
	copy(distCopy, distances)
	copy(predCopy, predecessors)

	if algorithmName == "" {
		algorithmName = "Unknown Algorithm"
	}

	return &Result{
		Distances:          distCopy,
		Predecessors:       predCopy,
		ExecutionTimeNanos: executionTime,
		AlgorithmName:      algorithmName,
	}, nil
}

// PrintResults prints formatted results including distances and execution time.
//
// Displays shortest distances from the source vertex to all other vertices,
// marking unreachable vertices clearly. Also shows algorithm execution time.
func (r *Result) PrintResults(source int) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("%s Results\n", r.AlgorithmName)
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("Execution time: %.3f ms\n", r.ExecutionTimeMillis())
	fmt.Printf("Source vertex: %d\n", source)
	fmt.Println(strings.Repeat("-", 30))

	for i := 0; i < len(r.Distances); i++ {
		if math.IsInf(r.Distances[i], 1) {
			fmt.Printf("  To vertex %3d: UNREACHABLE\n", i)
		} else {
			fmt.Printf("  To vertex %3d: %8.2f\n", i, r.Distances[i])
		}
	}
	fmt.Println()
}

// Path reconstructs the shortest path from source to the specified target vertex.
//
// Returns a slice of vertices representing the shortest path, or an empty slice
// if the target is unreachable. Returns an error if the target vertex is invalid.
func (r *Result) Path(target int) ([]int, error) {
	if target < 0 || target >= len(r.Distances) {
		return nil, fmt.Errorf("invalid target vertex: %d", target)
	}

	path := make([]int, 0)

	// Check if target is reachable
	if math.IsInf(r.Distances[target], 1) {
		return path, nil // Return empty path for unreachable vertices
	}

	// Reconstruct path by following predecessors
	current := target
	for current != -1 {
		path = append(path, current)
		current = r.Predecessors[current]
	}

	// Reverse to get path from source to target
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path, nil
}

// ExecutionTimeMillis returns the execution time in milliseconds.
func (r *Result) ExecutionTimeMillis() float64 {
	return float64(r.ExecutionTimeNanos) / 1_000_000.0
}

// IsReachable checks if the specified vertex is reachable from the source.
//
// Returns true if the vertex is reachable, false otherwise.
// Returns an error if the vertex is invalid.
func (r *Result) IsReachable(vertex int) (bool, error) {
	if vertex < 0 || vertex >= len(r.Distances) {
		return false, fmt.Errorf("invalid vertex: %d", vertex)
	}
	return !math.IsInf(r.Distances[vertex], 1), nil
}

// ReachableCount returns the number of vertices reachable from the source.
func (r *Result) ReachableCount() int {
	count := 0
	for _, dist := range r.Distances {
		if !math.IsInf(dist, 1) {
			count++
		}
	}
	return count
}

// MaxDistance returns the maximum finite distance in the result.
// Returns 0 if no finite distances exist.
func (r *Result) MaxDistance() float64 {
	maxDist := 0.0
	for _, dist := range r.Distances {
		if !math.IsInf(dist, 1) && dist > maxDist {
			maxDist = dist
		}
	}
	return maxDist
}

// AvgDistance returns the average distance to reachable vertices.
// Returns 0 if no vertices are reachable.
func (r *Result) AvgDistance() float64 {
	sum := 0.0
	count := 0
	for _, dist := range r.Distances {
		if !math.IsInf(dist, 1) && dist > 0 { // Exclude source vertex (distance 0)
			sum += dist
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// Summary returns a concise summary of the results.
func (r *Result) Summary() string {
	return fmt.Sprintf("%s: %d/%d reachable vertices, max distance %.2f, avg distance %.2f, time %.3f ms",
		r.AlgorithmName,
		r.ReachableCount(),
		len(r.Distances),
		r.MaxDistance(),
		r.AvgDistance(),
		r.ExecutionTimeMillis())
}

// CompareWith compares this result with another result and reports differences.
// Returns true if results are identical (within tolerance), false otherwise.
func (r *Result) CompareWith(other *Result) bool {
	if len(r.Distances) != len(other.Distances) {
		fmt.Printf("❌ Array length mismatch: %d vs %d\n", len(r.Distances), len(other.Distances))
		return false
	}

	match := true
	for i := 0; i < len(r.Distances); i++ {
		// Use relative tolerance for large distances, absolute for small ones
		tolerance := math.Max(1e-9, math.Abs(r.Distances[i])*1e-9)

		if math.Abs(r.Distances[i]-other.Distances[i]) > tolerance {
			if match {
				fmt.Printf("❌ Mismatch between %s and %s:\n", r.AlgorithmName, other.AlgorithmName)
				match = false
			}
			fmt.Printf("   Vertex %3d: %.6f vs %.6f (diff: %.2e)\n",
				i, r.Distances[i], other.Distances[i],
				math.Abs(r.Distances[i]-other.Distances[i]))
		}
	}

	return match
}
