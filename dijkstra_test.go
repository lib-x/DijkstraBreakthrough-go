package dijkstra

import (
	"math"
	"testing"
)

// TestGraphCreation tests graph creation and validation.
func TestGraphCreation(t *testing.T) {
	tests := []struct {
		name      string
		vertices  int
		wantError bool
	}{
		{"valid small graph", 5, false},
		{"valid large graph", 1000, false},
		{"invalid zero vertices", 0, true},
		{"invalid negative vertices", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph, err := NewGraph(tt.vertices)
			if (err != nil) != tt.wantError {
				t.Errorf("NewGraph() error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && graph.Vertices() != tt.vertices {
				t.Errorf("Graph.Vertices() = %d, want %d", graph.Vertices(), tt.vertices)
			}
		})
	}
}

// TestAddEdge tests edge addition with various weights.
func TestAddEdge(t *testing.T) {
	graph, _ := NewGraph(5)

	tests := []struct {
		name      string
		from      int
		to        int
		weight    float64
		wantError bool
	}{
		{"valid edge", 0, 1, 5.0, false},
		{"valid zero weight", 1, 2, 0.0, false},
		{"negative weight", 2, 3, -1.0, true},
		{"invalid from vertex", -1, 1, 5.0, true},
		{"invalid to vertex", 1, 10, 5.0, true},
		{"self-loop", 2, 2, 5.0, false}, // Self-loops are allowed
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := graph.AddEdge(tt.from, tt.to, tt.weight)
			if (err != nil) != tt.wantError {
				t.Errorf("AddEdge() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

// TestTraditionalDijkstra tests Dijkstra's algorithm correctness.
func TestTraditionalDijkstra(t *testing.T) {
	// Create a test graph
	//     1
	//   ↗ ↓ ↘
	//  0  →  2
	//     3
	graph, _ := NewGraph(3)
	_ = graph.AddEdge(0, 1, 1.0)
	_ = graph.AddEdge(0, 2, 3.0)
	_ = graph.AddEdge(1, 2, 1.0)

	result, err := TraditionalDijkstra(graph, 0)
	if err != nil {
		t.Fatalf("TraditionalDijkstra() error = %v", err)
	}

	// Check distances
	expectedDistances := []float64{0.0, 1.0, 2.0}
	for i, expected := range expectedDistances {
		if math.Abs(result.Distances[i]-expected) > 1e-9 {
			t.Errorf("Distance to vertex %d = %.2f, want %.2f",
				i, result.Distances[i], expected)
		}
	}

	// Check predecessors
	if result.Predecessors[0] != -1 {
		t.Errorf("Predecessor of source should be -1, got %d", result.Predecessors[0])
	}
	if result.Predecessors[1] != 0 {
		t.Errorf("Predecessor of vertex 1 = %d, want 0", result.Predecessors[1])
	}
	if result.Predecessors[2] != 1 {
		t.Errorf("Predecessor of vertex 2 = %d, want 1", result.Predecessors[2])
	}
}

// TestBreakthroughAlgorithm tests the breakthrough algorithm correctness.
func TestBreakthroughAlgorithm(t *testing.T) {
	graph, _ := NewGraph(3)
	_ = graph.AddEdge(0, 1, 1.0)
	_ = graph.AddEdge(0, 2, 3.0)
	_ = graph.AddEdge(1, 2, 1.0)

	result, err := BreakthroughAlgorithm(graph, 0)
	if err != nil {
		t.Fatalf("BreakthroughAlgorithm() error = %v", err)
	}

	expectedDistances := []float64{0.0, 1.0, 2.0}
	for i, expected := range expectedDistances {
		if math.Abs(result.Distances[i]-expected) > 1e-9 {
			t.Errorf("Distance to vertex %d = %.2f, want %.2f",
				i, result.Distances[i], expected)
		}
	}
}

// TestBellmanFord tests Bellman-Ford algorithm.
func TestBellmanFord(t *testing.T) {
	graph, _ := NewGraph(3)
	_ = graph.AddEdge(0, 1, 1.0)
	_ = graph.AddEdge(0, 2, 3.0)
	_ = graph.AddEdge(1, 2, 1.0)

	result, err := BellmanFord(graph, 0)
	if err != nil {
		t.Fatalf("BellmanFord() error = %v", err)
	}

	expectedDistances := []float64{0.0, 1.0, 2.0}
	for i, expected := range expectedDistances {
		if math.Abs(result.Distances[i]-expected) > 1e-9 {
			t.Errorf("Distance to vertex %d = %.2f, want %.2f",
				i, result.Distances[i], expected)
		}
	}
}

// TestAlgorithmsProduceSameResults verifies all algorithms produce identical results.
func TestAlgorithmsProduceSameResults(t *testing.T) {
	graphTypes := []string{"sparse", "dense", "path"}
	sizes := []int{10, 50, 100}

	for _, graphType := range graphTypes {
		for _, size := range sizes {
			t.Run(graphType+"_"+string(rune(size)), func(t *testing.T) {
				graph, err := NewTestGraph(graphType, size)
				if err != nil {
					t.Fatalf("NewTestGraph() error = %v", err)
				}

				dijkstra, err := TraditionalDijkstra(graph, 0)
				if err != nil {
					t.Fatalf("TraditionalDijkstra() error = %v", err)
				}

				breakthrough, err := BreakthroughAlgorithm(graph, 0)
				if err != nil {
					t.Fatalf("BreakthroughAlgorithm() error = %v", err)
				}

				bellman, err := BellmanFord(graph, 0)
				if err != nil {
					t.Fatalf("BellmanFord() error = %v", err)
				}

				// Compare distances
				for i := 0; i < graph.Vertices(); i++ {
					tolerance := math.Max(1e-9, math.Abs(dijkstra.Distances[i])*1e-9)
					if math.Abs(dijkstra.Distances[i]-breakthrough.Distances[i]) > tolerance {
						t.Errorf("Dijkstra vs Breakthrough mismatch at vertex %d: %.6f vs %.6f",
							i, dijkstra.Distances[i], breakthrough.Distances[i])
					}
					if math.Abs(dijkstra.Distances[i]-bellman.Distances[i]) > tolerance {
						t.Errorf("Dijkstra vs Bellman-Ford mismatch at vertex %d: %.6f vs %.6f",
							i, dijkstra.Distances[i], bellman.Distances[i])
					}
				}
			})
		}
	}
}

// TestPathReconstruction tests path reconstruction functionality.
func TestPathReconstruction(t *testing.T) {
	graph, _ := NewGraph(5)
	_ = graph.AddEdge(0, 1, 1.0)
	_ = graph.AddEdge(1, 2, 1.0)
	_ = graph.AddEdge(2, 3, 1.0)
	_ = graph.AddEdge(3, 4, 1.0)

	result, _ := TraditionalDijkstra(graph, 0)

	path, err := result.Path(4)
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}

	expectedPath := []int{0, 1, 2, 3, 4}
	if len(path) != len(expectedPath) {
		t.Fatalf("Path length = %d, want %d", len(path), len(expectedPath))
	}

	for i, v := range path {
		if v != expectedPath[i] {
			t.Errorf("Path[%d] = %d, want %d", i, v, expectedPath[i])
		}
	}
}

// TestUnreachableVertices tests handling of unreachable vertices.
func TestUnreachableVertices(t *testing.T) {
	graph, _ := NewGraph(4)
	_ = graph.AddEdge(0, 1, 1.0)
	// Vertices 2 and 3 are unreachable from 0

	result, _ := TraditionalDijkstra(graph, 0)

	if !math.IsInf(result.Distances[2], 1) {
		t.Errorf("Distance to unreachable vertex should be infinity, got %.2f", result.Distances[2])
	}

	reachable, _ := result.IsReachable(1)
	if !reachable {
		t.Error("Vertex 1 should be reachable")
	}

	unreachable, _ := result.IsReachable(2)
	if unreachable {
		t.Error("Vertex 2 should be unreachable")
	}
}

// TestInvalidSource tests error handling for invalid source vertices.
func TestInvalidSource(t *testing.T) {
	graph, _ := NewGraph(5)

	tests := []struct {
		name   string
		source int
	}{
		{"negative source", -1},
		{"source out of bounds", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := TraditionalDijkstra(graph, tt.source)
			if err == nil {
				t.Error("Expected error for invalid source, got nil")
			}

			_, err = BreakthroughAlgorithm(graph, tt.source)
			if err == nil {
				t.Error("Expected error for invalid source, got nil")
			}

			_, err = BellmanFord(graph, tt.source)
			if err == nil {
				t.Error("Expected error for invalid source, got nil")
			}
		})
	}
}

// TestGraphProperties tests various graph property methods.
func TestGraphProperties(t *testing.T) {
	graph, _ := NewGraph(5)
	_ = graph.AddEdge(0, 1, 5.0)
	_ = graph.AddEdge(1, 2, 3.0)
	_ = graph.AddEdge(2, 3, 10.0)

	if graph.EdgeCount() != 3 {
		t.Errorf("EdgeCount() = %d, want 3", graph.EdgeCount())
	}

	if graph.MaxWeight() != 10.0 {
		t.Errorf("MaxWeight() = %.2f, want 10.0", graph.MaxWeight())
	}

	if graph.MinWeight() != 3.0 {
		t.Errorf("MinWeight() = %.2f, want 3.0", graph.MinWeight())
	}

	if graph.HasNegativeWeights() {
		t.Error("HasNegativeWeights() = true, want false")
	}
}

// TestResultSummary tests result summary methods.
func TestResultSummary(t *testing.T) {
	graph, _ := NewGraph(5)
	_ = graph.AddEdge(0, 1, 1.0)
	_ = graph.AddEdge(1, 2, 2.0)
	_ = graph.AddEdge(2, 3, 3.0)

	result, _ := TraditionalDijkstra(graph, 0)

	if result.ReachableCount() != 4 {
		t.Errorf("ReachableCount() = %d, want 4", result.ReachableCount())
	}

	if result.MaxDistance() != 6.0 {
		t.Errorf("MaxDistance() = %.2f, want 6.0", result.MaxDistance())
	}

	summary := result.Summary()
	if summary == "" {
		t.Error("Summary() returned empty string")
	}
}

// TestOptimalClusterSize tests cluster size calculation.
func TestOptimalClusterSize(t *testing.T) {
	tests := []struct {
		n       int
		wantMin int
	}{
		{10, 1},
		{100, 2},
		{1000, 3},
		{10000, 5},
	}

	for _, tt := range tests {
		size := calculateOptimalClusterSize(tt.n)
		if size < tt.wantMin {
			t.Errorf("calculateOptimalClusterSize(%d) = %d, want >= %d",
				tt.n, size, tt.wantMin)
		}
	}
}

// BenchmarkDijkstra benchmarks Dijkstra's algorithm.
func BenchmarkDijkstra(b *testing.B) {
	graph, _ := NewTestGraph("sparse", 1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = TraditionalDijkstra(graph, 0)
	}
}

// BenchmarkBreakthrough benchmarks the breakthrough algorithm.
func BenchmarkBreakthrough(b *testing.B) {
	graph, _ := NewTestGraph("sparse", 1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = BreakthroughAlgorithm(graph, 0)
	}
}

// BenchmarkBellmanFord benchmarks Bellman-Ford algorithm.
func BenchmarkBellmanFord(b *testing.B) {
	graph, _ := NewTestGraph("sparse", 100) // Smaller for Bellman-Ford
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = BellmanFord(graph, 0)
	}
}
