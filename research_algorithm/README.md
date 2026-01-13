# Research Algorithm Implementation - O(m log^(2/3) n)

## Status: Experimental Implementation

This directory contains a research implementation of the breakthrough O(m log^(2/3) n) shortest-path algorithm from the STOC 2025 paper.

## Implementation Status

### ✅ Completed Components

1. **Red-Black Tree** (`red_black_tree.go`) - Fully functional
   - Balanced tree for managing block upper bounds
   - All operations tested and working

2. **Block-Based List** (`block_list.go`) - Fully functional
   - Implements Lemma 3.3 from the paper
   - Insert, BatchPrepend, Pull operations working

3. **BaseCase Algorithm** (`base_case.go`) - Working
   - Algorithm 2: Mini-Dijkstra
   - Correctly handles bounded searches

4. **FindPivots Algorithm** (`find_pivots.go`) - Working
   - Algorithm 1: Frontier reduction
   - Achieves |P| ≤ |W|/k property

5. **BMSSP Recursive Procedure** (`bmssp.go`) - Partial
   - Algorithm 3: Main recursive procedure
   - Works for simple graphs, needs refinement for complex cases

6. **Top-Level Interface** (`research_breakthrough.go`) - Functional
   - Provides public API
   - Includes comparison with traditional Dijkstra

### ⚠️ Known Limitations

1. **Long Path Graphs**: May not reach all vertices in very long paths
2. **Complex Graphs**: Some vertices may not be discovered in certain graph topologies
3. **Performance**: Not yet optimized, primarily for theoretical verification

### Test Results

- ✅ Red-Black Tree: All tests pass
- ✅ Block List: All tests pass
- ✅ BaseCase: All tests pass
- ✅ FindPivots: All tests pass
- ✅ Simple graphs (n≤5): All tests pass
- ⚠️ Complex graphs: Some failures on longer paths

## Usage

```go
import "github.com/lib-x/dijkstrabreakthrough-go/research_algorithm"

// Create graph
graph, _ := dijkstra.NewGraph(100)
// ... add edges ...

// Run research algorithm
result, err := research_algorithm.ResearchBreakthrough(graph, source)

// Compare with traditional Dijkstra
err := research_algorithm.CompareWithDijkstra(graph, source)
```

## Architecture

```
research_algorithm/
├── red_black_tree.go       # Balanced BST for block management
├── block_list.go           # Block-based linked list (Lemma 3.3)
├── base_case.go            # Algorithm 2: Mini-Dijkstra
├── find_pivots.go          # Algorithm 1: Frontier reduction
├── bmssp.go                # Algorithm 3: Recursive BMSSP
├── research_breakthrough.go # Public API
├── research_test.go        # Integration tests
└── debug_test.go           # Debug utilities

```

## Theoretical Background

Based on "A Deterministic Almost-Linear Time Algorithm for SSSP" (STOC 2025):
- **Time Complexity**: O(m log^(2/3) n)
- **Key Innovation**: Breaks the O(m + n log n) sorting barrier
- **Parameters**:
  - k = ⌊log^(1/3) n⌋ (pivot parameter)
  - t = ⌊log^(2/3) n⌋ (level parameter)

## Future Work

1. Complete edge relaxation logic for all graph types
2. Optimize termination conditions
3. Add comprehensive benchmarking
4. Performance tuning for large graphs

## Citation

```
Paper: "Breaking the Sorting Barrier for Directed Single-Source Shortest Paths"
Authors: Ran Duan, Jiayi Mao, Xiao Mao, Xinkai Shu, Longhui Yin
Conference: STOC 2025 (Best Paper Award)
ArXiv: https://arxiv.org/abs/2504.17033
```

##License

Same as parent project.
