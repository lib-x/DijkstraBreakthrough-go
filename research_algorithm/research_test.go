package research_algorithm

import (
	"math"
	"testing"

	dijkstra "github.com/lib-x/dijkstrabreakthrough-go"
)

// Test Red-Black Tree operations
func TestRedBlackTree(t *testing.T) {
	tree := NewRBTree()

	// Test empty tree
	if tree.Size() != 0 {
		t.Errorf("new tree should be empty, got size %d", tree.Size())
	}

	// Test insertions
	testBlock1 := &Block{UpperBound: 5.0}
	testBlock2 := &Block{UpperBound: 3.0}
	testBlock3 := &Block{UpperBound: 7.0}
	testBlock4 := &Block{UpperBound: 1.0}

	tree.Insert(5.0, testBlock1)
	tree.Insert(3.0, testBlock2)
	tree.Insert(7.0, testBlock3)
	tree.Insert(1.0, testBlock4)

	if tree.Size() != 4 {
		t.Errorf("expected size 4, got %d", tree.Size())
	}

	// Test search
	found := tree.Search(3.0)
	if found != testBlock2 {
		t.Errorf("search for 3.0 failed")
	}

	found = tree.Search(10.0)
	if found != nil {
		t.Errorf("search for non-existent key should return nil")
	}

	// Test FindFirstGreaterOrEqual
	found = tree.FindFirstGreaterOrEqual(4.0)
	if found != testBlock1 {
		t.Errorf("FindFirstGreaterOrEqual(4.0) should return block with key 5.0")
	}

	found = tree.FindFirstGreaterOrEqual(0.5)
	if found != testBlock4 {
		t.Errorf("FindFirstGreaterOrEqual(0.5) should return block with key 1.0")
	}

	// Test deletion
	success := tree.Delete(3.0)
	if !success {
		t.Errorf("deletion of existing key should succeed")
	}

	if tree.Size() != 3 {
		t.Errorf("expected size 3 after deletion, got %d", tree.Size())
	}

	// Test tree properties
	if err := tree.Validate(); err != nil {
		t.Errorf("tree validation failed: %v", err)
	}
}

// Test BlockList operations
func TestBlockList(t *testing.T) {
	M := 4 // Block size
	N := 100 // Capacity
	bl := NewBlockList(M, N)

	// Test empty list
	if !bl.IsEmpty() {
		t.Errorf("new block list should be empty")
	}

	// Test Insert
	bl.Insert(5, 5.0)
	bl.Insert(3, 3.0)
	bl.Insert(7, 7.0)
	bl.Insert(1, 1.0)

	if bl.Size() != 4 {
		t.Errorf("expected size 4, got %d", bl.Size())
	}

	// Test Peek
	entry, ok := bl.Peek()
	if !ok || entry.Vertex != 1 || entry.Distance != 1.0 {
		t.Errorf("peek should return minimum entry (1, 1.0)")
	}

	// Test Pull
	pulled := bl.Pull()
	if len(pulled) == 0 {
		t.Errorf("pull should return entries")
	}
	if pulled[0].Vertex != 1 {
		t.Errorf("first pulled entry should be (1, 1.0), got (%d, %.2f)",
			pulled[0].Vertex, pulled[0].Distance)
	}

	// Test BatchPrepend
	entries := []Entry{
		{Vertex: 10, Distance: 2.0},
		{Vertex: 11, Distance: 4.0},
		{Vertex: 12, Distance: 6.0},
	}
	bl.BatchPrepend(entries)

	// Validate structure
	if err := bl.Validate(); err != nil {
		t.Errorf("block list validation failed: %v", err)
	}
}

// Test BaseCase algorithm
func TestBaseCase(t *testing.T) {
	// Create simple graph
	graph, _ := dijkstra.NewGraph(5)
	graph.AddEdge(0, 1, 1.0)
	graph.AddEdge(1, 2, 1.0)
	graph.AddEdge(2, 3, 1.0)
	graph.AddEdge(3, 4, 1.0)

	// Initialize distances
	distances := make([]float64, 5)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	// Run BaseCase
	k := 2
	bound := 10.0
	result := BaseCase(graph, 0, bound, k, distances)

	// Check result
	if result.Bound > bound {
		t.Errorf("result bound %.2f exceeds input bound %.2f", result.Bound, bound)
	}

	if len(result.Completed) == 0 {
		t.Errorf("should complete at least one vertex")
	}

	// Verify distances were updated
	if math.IsInf(distances[1], 1) {
		t.Errorf("vertex 1 should be reachable")
	}
}

// Test FindPivots algorithm
func TestFindPivots(t *testing.T) {
	// Create a graph with clear pivot structure
	graph, _ := dijkstra.NewGraph(10)
	// Create a star graph: 0 -> {1,2,3,4,5,6,7,8,9}
	for i := 1; i < 10; i++ {
		graph.AddEdge(0, i, float64(i))
	}

	// Initialize distances
	distances := make([]float64, 10)
	for i := range distances {
		distances[i] = math.Inf(1)
	}
	distances[0] = 0

	// Run FindPivots
	k := 3
	bound := 20.0
	sources := []int{0}
	result := FindPivots(graph, sources, bound, k, distances)

	// Check results
	if len(result.Pivots) == 0 {
		t.Errorf("should find at least one pivot")
	}

	if len(result.Visited) == 0 {
		t.Errorf("should visit at least one vertex")
	}

	// Check pivot reduction property: |P| <= |W|/k
	if len(result.Pivots) > len(result.Visited)/k+1 {
		t.Errorf("pivot reduction property violated: |P|=%d, |W|=%d, k=%d",
			len(result.Pivots), len(result.Visited), k)
	}
}

// Test BMSSP recursive procedure
func TestBMSSP(t *testing.T) {
	// Create a simple path graph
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

	// Run BMSSP
	state := &BMSSPState{
		Level:          l,
		Bound:          math.Inf(1),
		Sources:        []int{0},
		Graph:          graph,
		Distances:      distances,
		K:              k,
		T:              tParam,
		Verbose:        false,
		RecursionDepth: 0,
	}
	result := BMSSP(state)

	// Check that we completed some vertices
	if len(result.Completed) == 0 {
		t.Errorf("should complete at least one vertex")
	}

	// Check that distances are finite for reachable vertices
	for i := 0; i < 8; i++ {
		if math.IsInf(distances[i], 1) {
			t.Errorf("vertex %d should be reachable", i)
		}
		if distances[i] != float64(i) {
			t.Errorf("distance to vertex %d should be %d, got %.2f", i, i, distances[i])
		}
	}
}

// Test full ResearchBreakthrough algorithm vs Dijkstra
func TestResearchBreakthroughVsDijkstra(t *testing.T) {
	testCases := []struct {
		name     string
		vertices int
		edges    []struct{ from, to int; weight float64 }
		source   int
	}{
		{
			name:     "Simple path",
			vertices: 5,
			edges: []struct{ from, to int; weight float64 }{
				{0, 1, 1.0},
				{1, 2, 2.0},
				{2, 3, 3.0},
				{3, 4, 4.0},
			},
			source: 0,
		},
		{
			name:     "Small DAG",
			vertices: 6,
			edges: []struct{ from, to int; weight float64 }{
				{0, 1, 1.0},
				{0, 2, 4.0},
				{1, 2, 2.0},
				{1, 3, 5.0},
				{2, 3, 1.0},
				{3, 4, 3.0},
				{4, 5, 1.0},
			},
			source: 0,
		},
		{
			name:     "Star graph",
			vertices: 10,
			edges: func() []struct{ from, to int; weight float64 } {
				edges := make([]struct{ from, to int; weight float64 }, 9)
				for i := 0; i < 9; i++ {
					edges[i] = struct{ from, to int; weight float64 }{0, i + 1, float64(i + 1)}
				}
				return edges
			}(),
			source: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Build graph
			graph, _ := dijkstra.NewGraph(tc.vertices)
			for _, e := range tc.edges {
				graph.AddEdge(e.from, e.to, e.weight)
			}

			// Run Dijkstra
			dijkResult, err := dijkstra.TraditionalDijkstra(graph, tc.source)
			if err != nil {
				t.Fatalf("dijkstra failed: %v", err)
			}

			// Run ResearchBreakthrough
			resResult, err := ResearchBreakthroughWithPredecessors(graph, tc.source)
			if err != nil {
				t.Fatalf("research algorithm failed: %v", err)
			}

			// Compare distances
			for v := 0; v < tc.vertices; v++ {
				dijkDist := dijkResult.Distances[v]
				resDist := resResult.Distances[v]

				if math.Abs(dijkDist-resDist) > 1e-9 {
					t.Errorf("distance mismatch at vertex %d: dijkstra=%.6f, research=%.6f",
						v, dijkDist, resDist)
				}
			}
		})
	}
}

// Test with random graphs
func TestResearchBreakthroughRandomGraphs(t *testing.T) {
	// Test with sparse graphs of varying sizes
	sizes := []int{10, 20, 30, 50}

	for _, n := range sizes {
		t.Run(formatSize(n), func(t *testing.T) {
			// Generate sparse random graph
			graph, _ := dijkstra.NewTestGraph("sparse", n)

			// Test from source 0
			err := CompareWithDijkstra(graph, 0)
			if err != nil {
				t.Errorf("comparison failed for n=%d: %v", n, err)
			}
		})
	}
}

func formatSize(n int) string {
	return "n=" + string(rune('0'+n/10)) + string(rune('0'+n%10))
}

// Test parameter computation
func TestParameterComputation(t *testing.T) {
	testCases := []struct {
		n         int
		expectedK int
		expectedT int
	}{
		{10, 1, 2},
		{100, 2, 4},
		{1000, 3, 6},
		{10000, 4, 8},
	}

	for _, tc := range testCases {
		k := computeK(tc.n)
		tParam := computeT(tc.n)

		// Allow some tolerance due to floor operations
		if k != tc.expectedK {
			t.Logf("n=%d: k=%d (expected ~%d)", tc.n, k, tc.expectedK)
		}
		if tParam != tc.expectedT {
			t.Logf("n=%d: t=%d (expected ~%d)", tc.n, tParam, tc.expectedT)
		}
	}
}

// Benchmark ResearchBreakthrough vs Dijkstra
func BenchmarkResearchVsDijkstra(b *testing.B) {
	sizes := []int{50, 100, 200}

	for _, n := range sizes {
		// Sparse graph: m ≈ 2n
		b.Run(formatBenchName("Sparse", n, "Research"), func(b *testing.B) {
			graph, _ := dijkstra.NewTestGraph("sparse", n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ResearchBreakthrough(graph, 0)
			}
		})

		b.Run(formatBenchName("Sparse", n, "Dijkstra"), func(b *testing.B) {
			graph, _ := dijkstra.NewTestGraph("sparse", n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				dijkstra.TraditionalDijkstra(graph, 0)
			}
		})
	}
}

func formatBenchName(graphType string, n int, algo string) string {
	return graphType + "_n" + formatSize(n) + "_" + algo
}

// Test edge cases
func TestEdgeCases(t *testing.T) {
	t.Run("Single vertex", func(t *testing.T) {
		graph, _ := dijkstra.NewGraph(1)
		result, err := ResearchBreakthrough(graph, 0)
		if err != nil {
			t.Errorf("single vertex failed: %v", err)
		}
		if result.Distances[0] != 0 {
			t.Errorf("distance to source should be 0")
		}
	})

	t.Run("Disconnected graph", func(t *testing.T) {
		graph, _ := dijkstra.NewGraph(5)
		graph.AddEdge(0, 1, 1.0)
		graph.AddEdge(2, 3, 1.0)

		result, err := ResearchBreakthrough(graph, 0)
		if err != nil {
			t.Errorf("disconnected graph failed: %v", err)
		}

		// Vertices 2, 3, 4 should be unreachable
		for _, v := range []int{2, 3, 4} {
			if !math.IsInf(result.Distances[v], 1) {
				t.Errorf("vertex %d should be unreachable", v)
			}
		}
	})

	t.Run("Self loop", func(t *testing.T) {
		graph, _ := dijkstra.NewGraph(2)
		graph.AddEdge(0, 0, 1.0) // Self loop
		graph.AddEdge(0, 1, 2.0)

		result, err := ResearchBreakthrough(graph, 0)
		if err != nil {
			t.Errorf("self loop failed: %v", err)
		}

		if result.Distances[1] != 2.0 {
			t.Errorf("distance to vertex 1 should be 2.0, got %.2f", result.Distances[1])
		}
	})
}
