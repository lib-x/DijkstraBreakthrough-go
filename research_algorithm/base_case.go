package research_algorithm

import (
	"container/heap"
	"math"

	dijkstra "github.com/lib-x/dijkstrabreakthrough-go"
)

// BaseCaseResult represents the result of BaseCase algorithm
type BaseCaseResult struct {
	Bound     float64 // Updated bound B'
	Completed []int   // Set of completed vertices U
}

// priorityItem represents an item in the priority queue
type priorityItem struct {
	vertex   int
	distance float64
	index    int // index in heap
}

// priorityQueue implements heap.Interface for Dijkstra's algorithm
type priorityQueue []*priorityItem

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	return pq[i].distance < pq[j].distance
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *priorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*priorityItem)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

// BaseCase implements Algorithm 2 from the paper: Mini-Dijkstra
//
// Given a bound B, a source vertex source, and parameter k, this algorithm
// performs a limited Dijkstra search that terminates after processing k+1 vertices
// or when all remaining distances exceed B.
//
// Parameters:
//   - graph: The input graph
//   - source: Starting vertex
//   - bound: Upper bound B on distances to consider
//   - k: Parameter controlling termination (process at most k+1 vertices)
//   - distances: Global distance array (modified in place)
//
// Returns:
//   - BaseCaseResult containing:
//   - Bound: Updated bound B' (either B or max distance in U)
//   - Completed: Set of vertices U processed with distance < B'
//
// Time complexity: O(k log k + t) where t is total degree of vertices in U
func BaseCase(
	graph *dijkstra.Graph,
	source int,
	bound float64,
	k int,
	distances []float64,
) BaseCaseResult {
	n := graph.Vertices()
	completed := make([]int, 0, k+1)
	inCompleted := make([]bool, n)

	// Initialize priority queue with source
	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	// Add source to queue if within bound
	if distances[source] < bound {
		heap.Push(&pq, &priorityItem{
			vertex:   source,
			distance: distances[source],
		})
	}

	// Track which vertices are in the queue
	inQueue := make([]bool, n)
	inQueue[source] = true

	// Keep track of all distances seen
	maxDistanceInU := distances[source]

	// Process vertices until we've extracted k+1 or queue is empty
	for len(pq) > 0 && len(completed) < k+1 {
		// Extract minimum
		item := heap.Pop(&pq).(*priorityItem)
		u := item.vertex

		inQueue[u] = false

		// Skip if already completed
		if inCompleted[u] {
			continue
		}

		// Add to completed set
		completed = append(completed, u)
		inCompleted[u] = true

		// Update max distance
		if distances[u] > maxDistanceInU {
			maxDistanceInU = distances[u]
		}

		// Relax outgoing edges
		neighbors, _ := graph.Neighbors(u)
		for _, edge := range neighbors {
			v := edge.To
			newDist := distances[u] + edge.Weight

			// Only process if new distance is better and within bound
			if newDist < distances[v] && newDist < bound {
				// Update distance
				distances[v] = newDist

				// Add to queue if not already there
				if !inQueue[v] && !inCompleted[v] {
					heap.Push(&pq, &priorityItem{
						vertex:   v,
						distance: newDist,
					})
					inQueue[v] = true
				}
			}
		}
	}

	// Determine return bound
	var returnBound float64
	if len(completed) <= k {
		// Completed at most k vertices: return original bound
		returnBound = bound
	} else {
		// Completed k+1 vertices: return max distance in U
		returnBound = maxDistanceInU

		// Filter completed to only include vertices with distance < returnBound
		filtered := make([]int, 0, len(completed))
		for _, v := range completed {
			if distances[v] < returnBound {
				filtered = append(filtered, v)
			}
		}
		completed = filtered
	}

	return BaseCaseResult{
		Bound:     returnBound,
		Completed: completed,
	}
}

// BaseCaseMultiSource implements BaseCase for multiple sources
//
// This is similar to BaseCase but starts from a set of sources rather than
// a single source. All sources are initially added to the priority queue.
//
// Parameters:
//   - graph: The input graph
//   - sources: Set of starting vertices
//   - bound: Upper bound B on distances to consider
//   - k: Parameter controlling termination
//   - distances: Global distance array
//
// Returns:
//   - BaseCaseResult with updated bound and completed vertices
func BaseCaseMultiSource(
	graph *dijkstra.Graph,
	sources []int,
	bound float64,
	k int,
	distances []float64,
) BaseCaseResult {
	n := graph.Vertices()
	completed := make([]int, 0, k+1)
	inCompleted := make([]bool, n)

	// Initialize priority queue with all sources
	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	inQueue := make([]bool, n)
	maxDistanceInU := 0.0

	// Add all sources to queue
	for _, source := range sources {
		if distances[source] < bound {
			heap.Push(&pq, &priorityItem{
				vertex:   source,
				distance: distances[source],
			})
			inQueue[source] = true

			if distances[source] > maxDistanceInU {
				maxDistanceInU = distances[source]
			}
		}
	}

	// If no sources within bound, return empty result
	if len(pq) == 0 {
		return BaseCaseResult{
			Bound:     bound,
			Completed: completed,
		}
	}

	// Process vertices until we've extracted k+1 or queue is empty
	for len(pq) > 0 && len(completed) < k+1 {
		// Extract minimum
		item := heap.Pop(&pq).(*priorityItem)
		u := item.vertex

		inQueue[u] = false

		// Skip if already completed
		if inCompleted[u] {
			continue
		}

		// Add to completed set
		completed = append(completed, u)
		inCompleted[u] = true

		// Update max distance
		if distances[u] > maxDistanceInU {
			maxDistanceInU = distances[u]
		}

		// Relax outgoing edges
		neighbors, _ := graph.Neighbors(u)
		for _, edge := range neighbors {
			v := edge.To
			newDist := distances[u] + edge.Weight

			// Only process if new distance is better and within bound
			if newDist < distances[v] && newDist < bound {
				// Update distance
				distances[v] = newDist

				// Add to queue if not already there
				if !inQueue[v] && !inCompleted[v] {
					heap.Push(&pq, &priorityItem{
						vertex:   v,
						distance: newDist,
					})
					inQueue[v] = true
				}
			}
		}
	}

	// Determine return bound
	var returnBound float64
	if len(completed) <= k {
		// Completed at most k vertices: return original bound
		returnBound = bound
	} else {
		// Completed k+1 vertices: return max distance in U
		returnBound = maxDistanceInU

		// Filter completed to only include vertices with distance < returnBound
		filtered := make([]int, 0, len(completed))
		for _, v := range completed {
			if distances[v] < returnBound {
				filtered = append(filtered, v)
			}
		}
		completed = filtered
	}

	return BaseCaseResult{
		Bound:     returnBound,
		Completed: completed,
	}
}

// computeK calculates the parameter k = ⌊log^(1/3)(n)⌋
func computeK(n int) int {
	if n <= 1 {
		return 1
	}
	logN := math.Log(float64(n))
	k := int(math.Pow(logN, 1.0/3.0))
	if k < 1 {
		k = 1
	}
	return k
}

// computeT calculates the parameter t = ⌊log^(2/3)(n)⌋
func computeT(n int) int {
	if n <= 1 {
		return 1
	}
	logN := math.Log(float64(n))
	t := int(math.Pow(logN, 2.0/3.0))
	if t < 1 {
		t = 1
	}
	return t
}

// computeM calculates the block size M = 2^((l-1)t) for recursion level l
func computeM(l, t int) int {
	if l <= 0 {
		return 1
	}
	exponent := (l - 1) * t
	m := 1 << uint(exponent) // 2^exponent
	return m
}

// computeMaxLevel calculates the maximum recursion depth ⌈(log n)/t⌉
func computeMaxLevel(n, t int) int {
	if n <= 1 || t < 1 {
		return 0
	}
	logN := math.Log(float64(n))
	level := int(math.Ceil(logN / float64(t)))
	return level
}
