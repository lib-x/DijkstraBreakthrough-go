package research_algorithm

import (
	"fmt"
	"math"

	dijkstra "github.com/lib-x/dijkstrabreakthrough-go"
)

// BMSSPResult represents the result of BMSSP algorithm
type BMSSPResult struct {
	Bound     float64 // Updated bound B'
	Completed []int   // Set of completed vertices U
}

// BMSSPState maintains state during BMSSP execution
type BMSSPState struct {
	Level       int           // Current recursion level l
	Bound       float64       // Upper bound B
	Sources     []int         // Source set S
	Graph       *dijkstra.Graph
	Distances   []float64     // Global distance array
	K           int           // Pivot parameter k
	T           int           // Level parameter t
	Verbose     bool          // Debug output
	RecursionDepth int        // Current recursion depth (for debugging)
}

// BMSSP implements Algorithm 3 from the paper: Bounded Multi-Source Shortest Path
//
// This is the main recursive procedure that combines FindPivots, BaseCase, and
// the block-based data structure to achieve O(m log^(2/3) n) complexity.
//
// Parameters:
//   - state: BMSSP state containing all necessary parameters
//
// Returns:
//   - BMSSPResult containing updated bound B' and completed vertices U
//
// Time complexity: O((k·l + t·l/k + t)|U|) per call
func BMSSP(state *BMSSPState) BMSSPResult {
	if state.Verbose {
		indent := ""
		for i := 0; i < state.RecursionDepth; i++ {
			indent += "  "
		}
		fmt.Printf("%sBMSSP(level=%d, bound=%.2f, |S|=%d)\n",
			indent, state.Level, state.Bound, len(state.Sources))
	}

	// Base case: level 0
	if state.Level == 0 {
		result := BaseCaseMultiSource(
			state.Graph,
			state.Sources,
			state.Bound,
			state.K,
			state.Distances,
		)
		return BMSSPResult{
			Bound:     result.Bound,
			Completed: result.Completed,
		}
	}

	// Step 2: Find pivots
	pivotsResult := FindPivots(
		state.Graph,
		state.Sources,
		state.Bound,
		state.K,
		state.Distances,
	)
	P := pivotsResult.Pivots
	W := pivotsResult.Visited

	if state.Verbose {
		indent := ""
		for i := 0; i < state.RecursionDepth; i++ {
			indent += "  "
		}
		fmt.Printf("%s  FindPivots: |P|=%d, |W|=%d\n", indent, len(P), len(W))
	}

	// Step 3: Initialize data structure D with block size M
	M := computeM(state.Level, state.T)
	D := NewBlockList(M, state.Graph.Vertices())

	// Step 4: Insert ALL vertices from W (not just pivots) into D
	// This ensures that all discovered vertices will be processed
	for _, v := range W {
		if state.Distances[v] < state.Bound {
			D.Insert(v, state.Distances[v])
		}
	}

	// Step 5: Initialize iteration variables
	U := make(map[int]bool)          // Completed vertices
	allCompleted := make([]int, 0)   // List of all completed vertices
	minBoundSeen := state.Bound      // Track minimum bound seen

	// Calculate termination threshold
	// For single-source shortest paths, we want to process all reachable vertices
	// So we use a large threshold or check if D is empty
	maxVertices := state.K * (1 << uint(state.Level*state.T)) // k·2^(lt)

	// For small graphs or when we want completeness, increase the limit
	if maxVertices < state.Graph.Vertices() {
		maxVertices = state.Graph.Vertices()
	}

	iteration := 0

	// Step 6: Main loop - continue until D is empty or we've processed enough vertices
	for len(U) < maxVertices && !D.IsEmpty() {
		iteration++

		// Step 6b: Pull M entries from D
		entries := D.Pull()
		if len(entries) == 0 {
			break
		}

		// Extract sources and compute bound for this batch
		Si := make([]int, 0, len(entries))
		Bi := state.Bound // Upper bound for this batch

		for _, entry := range entries {
			Si = append(Si, entry.Vertex)
			if entry.Distance > Bi {
				Bi = entry.Distance
			}
		}

		if len(Si) == 0 {
			continue
		}

		// Compute the actual bound (max distance in Si)
		actualBi := 0.0
		for _, s := range Si {
			if state.Distances[s] > actualBi {
				actualBi = state.Distances[s]
			}
		}
		if actualBi < Bi {
			Bi = actualBi
		}

		// Step 6c: Recursive call to BMSSP(l-1, Bi, Si)
		recursiveState := &BMSSPState{
			Level:          state.Level - 1,
			Bound:          state.Bound, // Use original bound
			Sources:        Si,
			Graph:          state.Graph,
			Distances:      state.Distances,
			K:              state.K,
			T:              state.T,
			Verbose:        state.Verbose,
			RecursionDepth: state.RecursionDepth + 1,
		}
		recursiveResult := BMSSP(recursiveState)

		Ui := recursiveResult.Completed
		BPrimei := recursiveResult.Bound

		if state.Verbose {
			indent := ""
			for i := 0; i < state.RecursionDepth; i++ {
				indent += "  "
			}
			fmt.Printf("%s  After recursion: Bi=%.2f, B'i=%.2f, |Ui|=%d\n",
				indent, Bi, BPrimei, len(Ui))
		}

		if BPrimei < minBoundSeen {
			minBoundSeen = BPrimei
		}

		// Step 6d: Add Ui to U
		for _, v := range Ui {
			if !U[v] {
				U[v] = true
				allCompleted = append(allCompleted, v)
			}
		}

		// Step 6e-6g: Relax edges and update D
		K := make([]Entry, 0) // Entries for BatchPrepend

		if state.Verbose {
			indent := ""
			for i := 0; i < state.RecursionDepth; i++ {
				indent += "  "
			}
			fmt.Printf("%s  Relaxing edges from %d vertices in Ui...\n", indent, len(Ui))
		}

		// Relax edges from vertices in Ui
		for _, u := range Ui {
			neighbors, _ := state.Graph.Neighbors(u)
			for _, edge := range neighbors {
				v := edge.To
				newDist := state.Distances[u] + edge.Weight

				if newDist < state.Distances[v] {
					oldDist := state.Distances[v]
					state.Distances[v] = newDist

					// Skip if already completed
					if U[v] {
						continue
					}

					// Debug output
					if state.Verbose {
						indent := ""
						for i := 0; i < state.RecursionDepth; i++ {
							indent += "  "
						}
						wasInf := math.IsInf(oldDist, 1)
						fmt.Printf("%s    Relaxed %d->%d: dist[%d]=%.2f (was %s)\n",
							indent, u, v, v, newDist, func() string {
								if wasInf {
									return "+Inf"
								}
								return fmt.Sprintf("%.2f", oldDist)
							}())
					}

					// Always add improved vertices to be processed
					// Categorize based on distance range
					if newDist >= Bi && newDist < state.Bound {
						// [Bi, B): Insert into D for later processing
						D.Insert(v, newDist)
						if state.Verbose {
							indent := ""
							for i := 0; i < state.RecursionDepth; i++ {
								indent += "  "
							}
							fmt.Printf("%s      -> Added to D (range [%.2f, %.2f))\n", indent, Bi, state.Bound)
						}
					} else if newDist < Bi && newDist < state.Bound {
						// Distance less than Bi: add to K for immediate processing
						K = append(K, Entry{Vertex: v, Distance: newDist})
						if state.Verbose {
							indent := ""
							for i := 0; i < state.RecursionDepth; i++ {
								indent += "  "
							}
							fmt.Printf("%s      -> Added to K (dist=%.2f < Bi=%.2f)\n", indent, newDist, Bi)
						}
					} else {
						if state.Verbose {
							indent := ""
							for i := 0; i < state.RecursionDepth; i++ {
								indent += "  "
							}
							fmt.Printf("%s      -> NOT ADDED (dist=%.2f not in any range, Bi=%.2f, B=%.2f)\n",
								indent, newDist, Bi, state.Bound)
						}
					}
				}
			}
		}

		if state.Verbose {
			indent := ""
			for i := 0; i < state.RecursionDepth; i++ {
				indent += "  "
			}
			fmt.Printf("%s  After relaxation: |K|=%d for BatchPrepend\n", indent, len(K))
		}

		// Add sources in [B'i, Bi) to K
		for _, s := range Si {
			if !U[s] && state.Distances[s] >= BPrimei && state.Distances[s] < Bi {
				K = append(K, Entry{Vertex: s, Distance: state.Distances[s]})
			}
		}

		// Step 6g: BatchPrepend K to D
		if len(K) > 0 {
			D.BatchPrepend(K)
		}

		// Check termination
		if len(U) >= maxVertices {
			break
		}
	}

	// Step 7: Compute final result
	BPrime := minBoundSeen
	if BPrime > state.Bound {
		BPrime = state.Bound
	}

	// Add vertices from W with distance < B' to U
	for _, v := range W {
		if state.Distances[v] < BPrime && !U[v] {
			U[v] = true
			allCompleted = append(allCompleted, v)
		}
	}

	if state.Verbose {
		indent := ""
		for i := 0; i < state.RecursionDepth; i++ {
			indent += "  "
		}
		fmt.Printf("%s  Returning: B'=%.2f, |U|=%d, iterations=%d\n",
			indent, BPrime, len(allCompleted), iteration)
	}

	return BMSSPResult{
		Bound:     BPrime,
		Completed: allCompleted,
	}
}

// BMSSPStats contains statistics about BMSSP execution
type BMSSPStats struct {
	Result          BMSSPResult
	MaxRecursionDepth int
	TotalIterations int
	EdgeRelaxations int
}

// BMSSPWithStats runs BMSSP and collects execution statistics
func BMSSPWithStats(state *BMSSPState) (BMSSPResult, BMSSPStats) {
	// For now, just run the algorithm
	// Could be extended to collect detailed statistics
	result := BMSSP(state)

	stats := BMSSPStats{
		Result:            result,
		MaxRecursionDepth: state.Level,
	}

	return result, stats
}

// validateBMSSPParameters checks if parameters are valid
func validateBMSSPParameters(state *BMSSPState) error {
	if state.Graph == nil {
		return fmt.Errorf("graph cannot be nil")
	}
	if state.Distances == nil {
		return fmt.Errorf("distances array cannot be nil")
	}
	if len(state.Distances) != state.Graph.Vertices() {
		return fmt.Errorf("distances array size mismatch")
	}
	if state.K < 1 {
		return fmt.Errorf("k must be >= 1, got %d", state.K)
	}
	if state.T < 1 {
		return fmt.Errorf("t must be >= 1, got %d", state.T)
	}
	if state.Level < 0 {
		return fmt.Errorf("level must be >= 0, got %d", state.Level)
	}
	if state.Bound <= 0 {
		return fmt.Errorf("bound must be positive, got %.2f", state.Bound)
	}
	if len(state.Sources) == 0 {
		return fmt.Errorf("sources cannot be empty")
	}
	return nil
}

// BMSSPSafe is a safe version of BMSSP that validates parameters
func BMSSPSafe(state *BMSSPState) (BMSSPResult, error) {
	if err := validateBMSSPParameters(state); err != nil {
		return BMSSPResult{}, err
	}
	result := BMSSP(state)
	return result, nil
}
