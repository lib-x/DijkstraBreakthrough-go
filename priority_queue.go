package dijkstra

import "container/heap"

// Item represents an item in the priority queue.
type Item struct {
	vertex   int     // vertex ID
	distance float64 // current distance estimate
	index    int     // index in the heap (maintained by heap.Interface)
}

// PriorityQueue implements heap.Interface and holds Items.
// It maintains vertices ordered by their distance estimates (min-heap).
//
// This priority queue is the core data structure for Dijkstra's algorithm,
// enabling O(log n) extract-min operations.
type PriorityQueue []*Item

// Len returns the number of items in the priority queue.
func (pq PriorityQueue) Len() int {
	return len(pq)
}

// Less reports whether the item at index i should sort before the item at index j.
// We want a min-heap based on distance, so we return true if distance[i] < distance[j].
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].distance < pq[j].distance
}

// Swap exchanges the items at indices i and j.
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

// Push adds an item to the priority queue.
// This method is used by heap.Push.
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

// Pop removes and returns the minimum item from the priority queue.
// This method is used by heap.Pop.
func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

// Update modifies the distance of an item in the priority queue.
// This is used when we find a shorter path to a vertex.
func (pq *PriorityQueue) Update(item *Item, vertex int, distance float64) {
	item.vertex = vertex
	item.distance = distance
	heap.Fix(pq, item.index)
}

// NewPriorityQueue creates a new empty priority queue.
func NewPriorityQueue() *PriorityQueue {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	return &pq
}

// PushItem is a convenience method that pushes a new item to the priority queue.
func (pq *PriorityQueue) PushItem(vertex int, distance float64) {
	heap.Push(pq, &Item{
		vertex:   vertex,
		distance: distance,
	})
}

// PopItem is a convenience method that pops the minimum item from the priority queue.
// Returns the vertex and distance, or -1 and infinity if the queue is empty.
func (pq *PriorityQueue) PopItem() (int, float64) {
	if pq.Len() == 0 {
		return -1, 0
	}
	item := heap.Pop(pq).(*Item)
	return item.vertex, item.distance
}

// IsEmpty returns true if the priority queue is empty.
func (pq *PriorityQueue) IsEmpty() bool {
	return pq.Len() == 0
}
