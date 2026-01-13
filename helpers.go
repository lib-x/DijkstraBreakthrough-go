package dijkstra

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// NewTestGraph creates test graphs with different characteristics for algorithm evaluation.
//
// This function generates various types of graphs to demonstrate the performance
// characteristics of different shortest-path algorithms. Each graph type is designed
// to highlight specific algorithmic strengths and weaknesses.
//
// Supported Graph Types:
//   - "sparse": Sparse graphs where m ≈ 2n (optimal for breakthrough algorithm)
//   - "dense": Dense graphs where m ≈ 0.3n² (may favor traditional algorithms)
//   - "path": Simple path graphs for correctness verification
//
// Graph Generation Strategy:
//   - Uses fixed random seed (42) for reproducible results
//   - Generates realistic edge weight distributions
//   - Ensures graph connectivity where appropriate
//   - Provides different edge densities for performance testing
//
// Parameters:
//   - graphType: the type of graph to create ("sparse", "dense", or "path")
//   - size: the number of vertices in the graph (must be positive)
//
// Returns:
//   - a new Graph object with the specified characteristics
//   - error if graphType is invalid or size is not positive
func NewTestGraph(graphType string, size int) (*Graph, error) {
	if size <= 0 {
		return nil, fmt.Errorf("graph size must be positive: %d", size)
	}

	graph, err := NewGraph(size)
	if err != nil {
		return nil, err
	}

	// Use fixed seed for reproducible results
	rng := rand.New(rand.NewSource(42))

	if size <= 100 {
		fmt.Printf("DEBUG: Creating %s graph with %d vertices...\n", graphType, size)
	}

	switch graphType {
	case "sparse":
		if err := createSparseGraph(graph, size, rng); err != nil {
			return nil, err
		}

	case "dense":
		if err := createDenseGraph(graph, size, rng); err != nil {
			return nil, err
		}

	case "path":
		if err := createPathGraph(graph, size); err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("unknown graph type: %s (supported: 'sparse', 'dense', 'path')", graphType)
	}

	if size <= 100 {
		fmt.Printf("DEBUG: Created graph with %d edges (density: %.3f)\n",
			graph.EdgeCount(),
			graph.Density())
	}

	return graph, nil
}

// createSparseGraph creates a sparse graph where edges ≈ 2n, optimal for the breakthrough algorithm.
func createSparseGraph(graph *Graph, size int, rng *rand.Rand) error {
	// Create a backbone path to ensure connectivity
	for i := 0; i < size-1; i++ {
		weight := 1.0 + rng.Float64()*9.0 // Weight between 1 and 10
		if err := graph.AddEdge(i, i+1, weight); err != nil {
			return err
		}
	}

	// Add additional random edges to reach ~2n total edges
	targetEdges := size * 2
	if targetEdges < size+10 {
		targetEdges = size + 10
	}

	currentEdges := size - 1
	maxAttempts := targetEdges * 3 // Prevent infinite loop

	for attempt := 0; attempt < maxAttempts && currentEdges < targetEdges; attempt++ {
		from := rng.Intn(size)
		to := rng.Intn(size)

		if from != to && rng.Float64() < 0.3 {
			weight := 5.0 + rng.Float64()*15.0 // Weight between 5 and 20
			if err := graph.AddEdge(from, to, weight); err == nil {
				currentEdges++
			}
		}
	}

	return nil
}

// createDenseGraph creates a dense graph where edges ≈ 0.3n², challenging for the breakthrough algorithm.
func createDenseGraph(graph *Graph, size int, rng *rand.Rand) error {
	// Adapt probability based on size to avoid excessive edges
	edgeProbability := 0.3
	if size > 100 {
		edgeProbability = math.Min(0.3, 200.0/float64(size))
	}

	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if i != j && rng.Float64() < edgeProbability {
				weight := 1.0 + rng.Float64()*14.0 // Weight between 1 and 15
				if err := graph.AddEdge(i, j, weight); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// createPathGraph creates a simple path graph for correctness verification.
func createPathGraph(graph *Graph, size int) error {
	// Create path 0 → 1 → 2 → ... → (size-1) with increasing weights
	for i := 0; i < size-1; i++ {
		weight := float64(i + 1) // Weight = vertex number + 1
		if err := graph.AddEdge(i, i+1, weight); err != nil {
			return err
		}
	}

	return nil
}

// AnalyzeComplexity performs comprehensive complexity analysis for algorithm comparison.
//
// This function calculates and displays theoretical operation counts for all three
// algorithms based on graph characteristics. It helps understand when each algorithm
// is expected to perform better and provides insights into the breakthrough's impact.
//
// Analysis Performed:
//   - Traditional Dijkstra: O(m + n log n) operation count
//   - Breakthrough Algorithm: O(m log^(2/3) n) operation count
//   - Bellman-Ford: O(mn) operation count
//   - Theoretical speedup calculations
//   - Performance predictions based on graph density
//
// Mathematical Formulation:
//
//	Dijkstra operations:        m + n * log₂(n)
//	Breakthrough operations:    m * log₂^(2/3)(n)
//	Bellman-Ford operations:    m * n
//
//	Speedup ratio = Dijkstra_ops / Breakthrough_ops
//
// Performance Insights:
//   - Sparse graphs (m ≈ n): Maximum benefit from breakthrough algorithm
//   - Medium density (m ≈ n log n): Significant improvement expected
//   - Dense graphs (m ≈ n²): Minimal benefit from new approach
func AnalyzeComplexity(numVertices, numEdges int) {
	// Input validation
	if numVertices <= 0 {
		fmt.Printf("Error: Number of vertices must be positive: %d\n", numVertices)
		return
	}
	if numEdges < 0 {
		fmt.Printf("Error: Number of edges cannot be negative: %d\n", numEdges)
		return
	}

	maxPossibleEdges := int64(numVertices) * int64(numVertices-1)
	if int64(numEdges) > maxPossibleEdges {
		fmt.Printf("Error: Too many edges for %d vertices: %d (max: %d)\n",
			numVertices, numEdges, maxPossibleEdges)
		return
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("THEORETICAL COMPLEXITY ANALYSIS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Graph characteristics: n=%d vertices, m=%d edges\n", numVertices, numEdges)

	// Calculate graph density
	graphDensity := float64(numEdges) / float64(maxPossibleEdges)
	fmt.Printf("Graph density: %.1f%% (%.3f)\n", graphDensity*100, graphDensity)

	// Classify graph type
	graphType := classifyGraphType(numVertices, numEdges, graphDensity)
	fmt.Printf("Graph classification: %s\n", graphType)

	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("THEORETICAL OPERATION COUNTS")
	fmt.Println(strings.Repeat("-", 40))

	// Calculate operation counts
	logN := math.Log2(float64(numVertices))

	dijkstraOps := float64(numEdges) + float64(numVertices)*logN
	breakthroughOps := float64(numEdges) * math.Pow(logN, 2.0/3.0)
	bellmanFordOps := float64(numEdges) * float64(numVertices)

	fmt.Printf("Dijkstra (traditional):  %15.0f operations\n", dijkstraOps)
	fmt.Printf("Breakthrough algorithm:  %15.0f operations\n", breakthroughOps)
	fmt.Printf("Bellman-Ford:            %15.0f operations\n", bellmanFordOps)

	// Calculate speedups
	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("THEORETICAL SPEEDUP ANALYSIS")
	fmt.Println(strings.Repeat("-", 40))

	breakthroughSpeedup := dijkstraOps / breakthroughOps
	dijkstraVsBellman := bellmanFordOps / dijkstraOps
	breakthroughVsBellman := bellmanFordOps / breakthroughOps

	fmt.Printf("Breakthrough vs Dijkstra:     %.2fx faster\n", breakthroughSpeedup)
	fmt.Printf("Dijkstra vs Bellman-Ford:     %.2fx faster\n", dijkstraVsBellman)
	fmt.Printf("Breakthrough vs Bellman-Ford: %.2fx faster\n", breakthroughVsBellman)

	// Performance prediction
	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("PERFORMANCE PREDICTION")
	fmt.Println(strings.Repeat("-", 40))

	printPerformancePrediction(breakthroughSpeedup)

	// Asymptotic growth analysis
	printAsymptoticGrowth(numVertices, numEdges)

	fmt.Println()
	fmt.Println("📊 This analysis demonstrates the theoretical foundations")
	fmt.Println("   of the breakthrough algorithm's performance improvements.")
	fmt.Println(strings.Repeat("=", 60))
}

// classifyGraphType classifies a graph based on its edge density.
func classifyGraphType(numVertices, numEdges int, density float64) string {
	if numEdges <= numVertices*2 {
		return "Very Sparse (m ≈ n)"
	} else if float64(numEdges) <= float64(numVertices)*math.Log2(float64(numVertices)) {
		return "Sparse (m ≈ n log n)"
	} else if density < 0.1 {
		return "Medium Density"
	}
	return "Dense (m ≈ n²)"
}

// printPerformancePrediction prints performance predictions based on speedup ratio.
func printPerformancePrediction(speedup float64) {
	if speedup > 1.5 {
		fmt.Println("✅ EXCELLENT: Breakthrough algorithm should provide significant speedup!")
		fmt.Printf("   Expected improvement: %.1fx faster than traditional Dijkstra\n", speedup)
	} else if speedup > 1.2 {
		fmt.Println("✅ GOOD: Breakthrough algorithm should provide noticeable speedup")
		fmt.Printf("   Expected improvement: %.1fx faster than traditional Dijkstra\n", speedup)
	} else if speedup > 1.05 {
		fmt.Println("⚡ MODERATE: Breakthrough algorithm should provide minor speedup")
		fmt.Printf("   Expected improvement: %.1fx faster than traditional Dijkstra\n", speedup)
	} else {
		fmt.Println("⚠️  LIMITED: Benefits may be minimal on this graph density")
		fmt.Println("   Traditional Dijkstra may perform comparably")
	}
}

// printAsymptoticGrowth prints asymptotic growth comparison for different graph sizes.
func printAsymptoticGrowth(numVertices, numEdges int) {
	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("ASYMPTOTIC GROWTH COMPARISON")
	fmt.Println(strings.Repeat("-", 40))

	fmt.Println("Graph Size    Dijkstra      Breakthrough   Speedup")
	fmt.Println(strings.Repeat("-", 50))

	testSizes := []int{1000, 10000, 100000, 1000000}
	for _, n := range testSizes {
		// Project same edge density
		density := float64(numEdges) / float64(numVertices)
		projectedEdges := int(density * float64(n))

		logN := math.Log2(float64(n))
		dijkOps := float64(projectedEdges) + float64(n)*logN
		breakOps := float64(projectedEdges) * math.Pow(logN, 2.0/3.0)
		speedup := dijkOps / breakOps

		fmt.Printf("n=%-7d  %10.0f     %10.0f      %.2fx\n",
			n, dijkOps, breakOps, speedup)
	}
}

// VerifyResults verifies that multiple algorithm results produce identical shortest path distances.
//
// This function performs comprehensive correctness verification by comparing the
// distance arrays produced by different shortest-path algorithms. It ensures that
// all algorithms compute the same shortest distances, validating implementation
// correctness.
//
// Verification Process:
//  1. Compare distance arrays element by element
//  2. Use numerical tolerance (1e-9) for floating-point comparisons
//  3. Report first discrepancy found with detailed information
//  4. Return overall verification status
//
// Parameters:
//   - results: variable number of Result objects to compare (minimum 2)
//
// Returns:
//   - true if all results are identical, false if any discrepancy is found
func VerifyResults(results ...*Result) bool {
	if len(results) < 2 {
		fmt.Println("Error: At least two results are required for verification")
		return false
	}

	// Validate all results have same array length
	expectedLength := len(results[0].Distances)
	for i := 1; i < len(results); i++ {
		if len(results[i].Distances) != expectedLength {
			fmt.Printf("❌ Array length mismatch: %s has %d elements, expected %d\n",
				results[i].AlgorithmName, len(results[i].Distances), expectedLength)
			return false
		}
	}

	fmt.Println()
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println("ALGORITHM CORRECTNESS VERIFICATION")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Comparing %d algorithm results with %d vertices\n", len(results), expectedLength)

	// Use first result as baseline
	baseline := results[0]
	fmt.Printf("Baseline: %s\n", baseline.AlgorithmName)

	allMatch := true

	// Compare each result against baseline
	for i := 1; i < len(results); i++ {
		current := results[i]
		fmt.Printf("Comparing: %s", current.AlgorithmName)

		if current.CompareWith(baseline) {
			fmt.Println(" ✅ PERFECT MATCH")
		} else {
			allMatch = false
		}
	}

	fmt.Println(strings.Repeat("-", 50))
	if allMatch {
		fmt.Println("✅ ALL ALGORITHMS PRODUCE IDENTICAL RESULTS")
		fmt.Println("   Correctness verification: PASSED")
	} else {
		fmt.Println("❌ DISCREPANCIES FOUND")
		fmt.Println("   Correctness verification: FAILED")
	}
	fmt.Println(strings.Repeat("-", 50))

	return allMatch
}
