package research_algorithm

import (
	"fmt"
	"math"
	"sort"
)

// Entry represents a vertex-distance pair in the data structure
type Entry struct {
	Vertex   int
	Distance float64
}

// Block represents a node in the block-based linked list
// Each block contains at most M entries
type Block struct {
	Entries    []Entry // Vertex-distance pairs, sorted by distance
	UpperBound float64 // Maximum distance in this block
	Next       *Block  // Pointer to next block in linked list
}

// NewBlock creates a new block with given entries
func NewBlock(entries []Entry) *Block {
	if len(entries) == 0 {
		return &Block{
			Entries:    []Entry{},
			UpperBound: 0,
			Next:       nil,
		}
	}

	// Sort entries by distance
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Distance < entries[j].Distance
	})

	// Calculate upper bound (max distance)
	upperBound := entries[len(entries)-1].Distance

	return &Block{
		Entries:    entries,
		UpperBound: upperBound,
		Next:       nil,
	}
}

// BlockList implements the block-based data structure from Lemma 3.3
// It maintains two sequences:
// - d0: Elements from BatchPrepend operations (linked list)
// - d1: Elements from Insert operations (linked list + Red-Black tree)
type BlockList struct {
	d0        *Block  // Head of d0 sequence (BatchPrepend)
	d1        *Block  // Head of d1 sequence (Insert)
	blockTree *RBTree // Red-Black tree for d1 block upper bounds
	m         int     // Block size parameter M
	n         int     // Total capacity N
	size      int     // Current number of elements
}

// NewBlockList creates a new block-based data structure
// Parameters:
//   - m: block size (M in the paper)
//   - n: total capacity (N in the paper)
func NewBlockList(m, n int) *BlockList {
	return &BlockList{
		d0:        nil,
		d1:        nil,
		blockTree: NewRBTree(),
		m:         m,
		n:         n,
		size:      0,
	}
}

// Size returns the current number of elements in the data structure
func (bl *BlockList) Size() int {
	return bl.size
}

// IsEmpty returns true if the data structure is empty
func (bl *BlockList) IsEmpty() bool {
	return bl.d0 == nil && bl.d1 == nil
}

// Insert adds a single vertex-distance pair to the d1 sequence
// Time complexity: O(log(N/M)) amortized
func (bl *BlockList) Insert(vertex int, distance float64) {
	entry := Entry{Vertex: vertex, Distance: distance}

	// Find appropriate block in d1 using the tree
	block := bl.blockTree.FindFirstGreaterOrEqual(distance)

	if block == nil {
		// No existing block can hold this entry, create a new one
		newBlock := NewBlock([]Entry{entry})
		bl.insertBlockIntoD1(newBlock)
	} else {
		// Insert into existing block
		bl.insertEntryIntoBlock(block, entry)
	}

	bl.size++
}

// insertBlockIntoD1 inserts a new block into the d1 linked list
func (bl *BlockList) insertBlockIntoD1(newBlock *Block) {
	// Insert at the end of d1 list
	if bl.d1 == nil {
		bl.d1 = newBlock
	} else {
		// Find the last block
		current := bl.d1
		for current.Next != nil {
			current = current.Next
		}
		current.Next = newBlock
	}

	// Add to tree
	bl.blockTree.Insert(newBlock.UpperBound, newBlock)
}

// insertEntryIntoBlock inserts an entry into an existing block
func (bl *BlockList) insertEntryIntoBlock(block *Block, entry Entry) {
	// Add entry to block
	block.Entries = append(block.Entries, entry)

	// Re-sort entries
	sort.Slice(block.Entries, func(i, j int) bool {
		return block.Entries[i].Distance < block.Entries[j].Distance
	})

	// Update upper bound
	block.UpperBound = block.Entries[len(block.Entries)-1].Distance

	// If block exceeds size M, split it
	if len(block.Entries) > bl.m {
		bl.splitBlock(block)
	}
}

// splitBlock splits a block that has exceeded the maximum size
func (bl *BlockList) splitBlock(block *Block) {
	if len(block.Entries) <= bl.m {
		return
	}

	// Split at midpoint
	mid := len(block.Entries) / 2
	leftEntries := make([]Entry, mid)
	rightEntries := make([]Entry, len(block.Entries)-mid)

	copy(leftEntries, block.Entries[:mid])
	copy(rightEntries, block.Entries[mid:])

	// Update original block with left half
	block.Entries = leftEntries
	block.UpperBound = leftEntries[len(leftEntries)-1].Distance

	// Create new block with right half
	newBlock := NewBlock(rightEntries)
	newBlock.Next = block.Next
	block.Next = newBlock

	// Update tree
	bl.blockTree.Insert(newBlock.UpperBound, newBlock)
}

// BatchPrepend adds a list of entries to the front of the d0 sequence
// Time complexity: O(L·log(L/M)) for L entries
func (bl *BlockList) BatchPrepend(entries []Entry) {
	if len(entries) == 0 {
		return
	}

	// Sort all entries by distance
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Distance < entries[j].Distance
	})

	// Split into blocks of size M
	blocks := bl.splitIntoBlocks(entries)

	// Prepend blocks to d0
	if len(blocks) > 0 {
		// Link new blocks together
		for i := 0; i < len(blocks)-1; i++ {
			blocks[i].Next = blocks[i+1]
		}

		// Link to existing d0
		blocks[len(blocks)-1].Next = bl.d0
		bl.d0 = blocks[0]
	}

	bl.size += len(entries)
}

// splitIntoBlocks splits entries into blocks of size at most M
func (bl *BlockList) splitIntoBlocks(entries []Entry) []*Block {
	var blocks []*Block

	for i := 0; i < len(entries); i += bl.m {
		end := i + bl.m
		if end > len(entries) {
			end = len(entries)
		}

		blockEntries := make([]Entry, end-i)
		copy(blockEntries, entries[i:end])

		block := NewBlock(blockEntries)
		blocks = append(blocks, block)
	}

	return blocks
}

// Pull extracts and returns up to M smallest entries from the data structure
// Time complexity: O(M)
func (bl *BlockList) Pull() []Entry {
	if bl.IsEmpty() {
		return []Entry{}
	}

	// Determine how many entries to pull
	pullCount := bl.m
	if bl.size < pullCount {
		pullCount = bl.size
	}

	result := make([]Entry, 0, pullCount)

	// Pull from d0 and d1 by comparing their minimums
	for len(result) < pullCount && !bl.IsEmpty() {
		// Get minimum from d0
		var minD0 float64 = math.Inf(1)
		if bl.d0 != nil && len(bl.d0.Entries) > 0 {
			minD0 = bl.d0.Entries[0].Distance
		}

		// Get minimum from d1
		var minD1 float64 = math.Inf(1)
		if bl.d1 != nil && len(bl.d1.Entries) > 0 {
			minD1 = bl.d1.Entries[0].Distance
		}

		// Pull from the sequence with smaller minimum
		if minD0 <= minD1 && bl.d0 != nil {
			result = append(result, bl.d0.Entries[0])
			bl.d0.Entries = bl.d0.Entries[1:]
			bl.size--

			// Remove empty block
			if len(bl.d0.Entries) == 0 {
				bl.d0 = bl.d0.Next
			}
		} else if bl.d1 != nil {
			result = append(result, bl.d1.Entries[0])
			bl.d1.Entries = bl.d1.Entries[1:]
			bl.size--

			// Remove empty block
			if len(bl.d1.Entries) == 0 {
				oldBlock := bl.d1
				bl.d1 = bl.d1.Next
				bl.blockTree.Delete(oldBlock.UpperBound)
			}
		}
	}

	return result
}

// PullWithBound extracts entries with distance < bound, up to M entries
// Returns the entries and the maximum distance pulled
func (bl *BlockList) PullWithBound(bound float64) ([]Entry, float64) {
	if bl.IsEmpty() {
		return []Entry{}, bound
	}

	result := make([]Entry, 0, bl.m)
	maxDistance := 0.0

	for len(result) < bl.m && !bl.IsEmpty() {
		// Get minimum from d0
		var minD0 float64 = math.Inf(1)
		if bl.d0 != nil && len(bl.d0.Entries) > 0 {
			minD0 = bl.d0.Entries[0].Distance
		}

		// Get minimum from d1
		var minD1 float64 = math.Inf(1)
		if bl.d1 != nil && len(bl.d1.Entries) > 0 {
			minD1 = bl.d1.Entries[0].Distance
		}

		// Check if minimum exceeds bound
		minVal := math.Min(minD0, minD1)
		if minVal >= bound {
			break
		}

		// Pull from the sequence with smaller minimum
		if minD0 <= minD1 && bl.d0 != nil {
			result = append(result, bl.d0.Entries[0])
			maxDistance = bl.d0.Entries[0].Distance
			bl.d0.Entries = bl.d0.Entries[1:]
			bl.size--

			// Remove empty block
			if len(bl.d0.Entries) == 0 {
				bl.d0 = bl.d0.Next
			}
		} else if bl.d1 != nil {
			result = append(result, bl.d1.Entries[0])
			maxDistance = bl.d1.Entries[0].Distance
			bl.d1.Entries = bl.d1.Entries[1:]
			bl.size--

			// Remove empty block
			if len(bl.d1.Entries) == 0 {
				oldBlock := bl.d1
				bl.d1 = bl.d1.Next
				bl.blockTree.Delete(oldBlock.UpperBound)
			}
		}
	}

	return result, maxDistance
}

// Peek returns the minimum entry without removing it
func (bl *BlockList) Peek() (Entry, bool) {
	if bl.IsEmpty() {
		return Entry{}, false
	}

	// Get minimum from d0
	var minD0 Entry
	hasD0 := false
	if bl.d0 != nil && len(bl.d0.Entries) > 0 {
		minD0 = bl.d0.Entries[0]
		hasD0 = true
	}

	// Get minimum from d1
	var minD1 Entry
	hasD1 := false
	if bl.d1 != nil && len(bl.d1.Entries) > 0 {
		minD1 = bl.d1.Entries[0]
		hasD1 = true
	}

	// Return the smaller one
	if hasD0 && (!hasD1 || minD0.Distance <= minD1.Distance) {
		return minD0, true
	}
	if hasD1 {
		return minD1, true
	}

	return Entry{}, false
}

// Validate checks the integrity of the data structure
func (bl *BlockList) Validate() error {
	// Validate d0 sequence
	count := 0
	for block := bl.d0; block != nil; block = block.Next {
		if len(block.Entries) > bl.m {
			return fmt.Errorf("d0 block exceeds size limit: %d > %d", len(block.Entries), bl.m)
		}
		count += len(block.Entries)

		// Check if entries are sorted
		for i := 1; i < len(block.Entries); i++ {
			if block.Entries[i].Distance < block.Entries[i-1].Distance {
				return fmt.Errorf("d0 block entries not sorted")
			}
		}
	}

	// Validate d1 sequence
	for block := bl.d1; block != nil; block = block.Next {
		if len(block.Entries) > bl.m {
			return fmt.Errorf("d1 block exceeds size limit: %d > %d", len(block.Entries), bl.m)
		}
		count += len(block.Entries)

		// Check if entries are sorted
		for i := 1; i < len(block.Entries); i++ {
			if block.Entries[i].Distance < block.Entries[i-1].Distance {
				return fmt.Errorf("d1 block entries not sorted")
			}
		}
	}

	// Validate tree
	if err := bl.blockTree.Validate(); err != nil {
		return fmt.Errorf("tree validation failed: %v", err)
	}

	// Check size consistency
	if count != bl.size {
		return fmt.Errorf("size mismatch: counted %d, stored %d", count, bl.size)
	}

	return nil
}

// String returns a string representation of the block list
func (bl *BlockList) String() string {
	return fmt.Sprintf("BlockList{size: %d, m: %d, d0_blocks: %d, d1_blocks: %d}",
		bl.size, bl.m, bl.countBlocks(bl.d0), bl.countBlocks(bl.d1))
}

// countBlocks counts the number of blocks in a linked list
func (bl *BlockList) countBlocks(head *Block) int {
	count := 0
	for block := head; block != nil; block = block.Next {
		count++
	}
	return count
}
