// Package research_algorithm implements the full O(m log^(2/3) n) breakthrough algorithm
// from the STOC 2025 paper "A Deterministic Almost-Linear Time Algorithm for SSSP".
package research_algorithm

import "fmt"

// Color represents the color of a Red-Black tree node
type Color bool

const (
	Red   Color = false
	Black Color = true
)

// RBNode represents a node in the Red-Black tree
// The tree stores block upper bounds as keys, with block pointers as values
type RBNode struct {
	key    float64 // Block upper bound
	value  *Block  // Pointer to the block
	color  Color
	left   *RBNode
	right  *RBNode
	parent *RBNode
}

// RBTree is a Red-Black tree implementation for storing block upper bounds
type RBTree struct {
	root *RBNode
	nil  *RBNode // Sentinel nil node
	size int
}

// NewRBTree creates a new Red-Black tree
func NewRBTree() *RBTree {
	nilNode := &RBNode{color: Black}
	return &RBTree{
		root: nilNode,
		nil:  nilNode,
		size: 0,
	}
}

// Size returns the number of nodes in the tree
func (t *RBTree) Size() int {
	return t.size
}

// Insert adds a new key-value pair to the tree
func (t *RBTree) Insert(key float64, value *Block) {
	// Create new node
	z := &RBNode{
		key:    key,
		value:  value,
		color:  Red,
		left:   t.nil,
		right:  t.nil,
		parent: t.nil,
	}

	// Standard BST insertion
	var y *RBNode = t.nil
	x := t.root

	for x != t.nil {
		y = x
		if z.key < x.key {
			x = x.left
		} else {
			x = x.right
		}
	}

	z.parent = y
	if y == t.nil {
		t.root = z
	} else if z.key < y.key {
		y.left = z
	} else {
		y.right = z
	}

	t.size++

	// Fix Red-Black tree properties
	t.insertFixup(z)
}

// insertFixup restores Red-Black tree properties after insertion
func (t *RBTree) insertFixup(z *RBNode) {
	for z.parent.color == Red {
		if z.parent == z.parent.parent.left {
			y := z.parent.parent.right
			if y.color == Red {
				// Case 1: Uncle is red
				z.parent.color = Black
				y.color = Black
				z.parent.parent.color = Red
				z = z.parent.parent
			} else {
				if z == z.parent.right {
					// Case 2: z is right child
					z = z.parent
					t.leftRotate(z)
				}
				// Case 3: z is left child
				z.parent.color = Black
				z.parent.parent.color = Red
				t.rightRotate(z.parent.parent)
			}
		} else {
			// Symmetric cases
			y := z.parent.parent.left
			if y.color == Red {
				// Case 1: Uncle is red
				z.parent.color = Black
				y.color = Black
				z.parent.parent.color = Red
				z = z.parent.parent
			} else {
				if z == z.parent.left {
					// Case 2: z is left child
					z = z.parent
					t.rightRotate(z)
				}
				// Case 3: z is right child
				z.parent.color = Black
				z.parent.parent.color = Red
				t.leftRotate(z.parent.parent)
			}
		}
	}
	t.root.color = Black
}

// leftRotate performs a left rotation around node x
func (t *RBTree) leftRotate(x *RBNode) {
	y := x.right
	x.right = y.left

	if y.left != t.nil {
		y.left.parent = x
	}

	y.parent = x.parent

	if x.parent == t.nil {
		t.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}

	y.left = x
	x.parent = y
}

// rightRotate performs a right rotation around node x
func (t *RBTree) rightRotate(x *RBNode) {
	y := x.left
	x.left = y.right

	if y.right != t.nil {
		y.right.parent = x
	}

	y.parent = x.parent

	if x.parent == t.nil {
		t.root = y
	} else if x == x.parent.right {
		x.parent.right = y
	} else {
		x.parent.left = y
	}

	y.right = x
	x.parent = y
}

// Search finds a node with the given key
func (t *RBTree) Search(key float64) *Block {
	node := t.searchNode(t.root, key)
	if node != t.nil {
		return node.value
	}
	return nil
}

// searchNode helper function to find a node
func (t *RBTree) searchNode(node *RBNode, key float64) *RBNode {
	if node == t.nil || key == node.key {
		return node
	}
	if key < node.key {
		return t.searchNode(node.left, key)
	}
	return t.searchNode(node.right, key)
}

// FindFirstGreaterOrEqual finds the first block with upper bound >= key
// Returns nil if no such block exists
func (t *RBTree) FindFirstGreaterOrEqual(key float64) *Block {
	result := t.nil
	x := t.root

	for x != t.nil {
		if x.key >= key {
			result = x
			x = x.left // Look for smaller valid key
		} else {
			x = x.right
		}
	}

	if result != t.nil {
		return result.value
	}
	return nil
}

// Delete removes a node with the given key from the tree
func (t *RBTree) Delete(key float64) bool {
	z := t.searchNode(t.root, key)
	if z == t.nil {
		return false
	}

	t.deleteNode(z)
	t.size--
	return true
}

// deleteNode removes a node from the tree
func (t *RBTree) deleteNode(z *RBNode) {
	y := z
	yOriginalColor := y.color
	var x *RBNode

	if z.left == t.nil {
		x = z.right
		t.transplant(z, z.right)
	} else if z.right == t.nil {
		x = z.left
		t.transplant(z, z.left)
	} else {
		y = t.minimum(z.right)
		yOriginalColor = y.color
		x = y.right

		if y.parent == z {
			x.parent = y
		} else {
			t.transplant(y, y.right)
			y.right = z.right
			y.right.parent = y
		}

		t.transplant(z, y)
		y.left = z.left
		y.left.parent = y
		y.color = z.color
	}

	if yOriginalColor == Black {
		t.deleteFixup(x)
	}
}

// deleteFixup restores Red-Black tree properties after deletion
func (t *RBTree) deleteFixup(x *RBNode) {
	for x != t.root && x.color == Black {
		if x == x.parent.left {
			w := x.parent.right
			if w.color == Red {
				// Case 1
				w.color = Black
				x.parent.color = Red
				t.leftRotate(x.parent)
				w = x.parent.right
			}
			if w.left.color == Black && w.right.color == Black {
				// Case 2
				w.color = Red
				x = x.parent
			} else {
				if w.right.color == Black {
					// Case 3
					w.left.color = Black
					w.color = Red
					t.rightRotate(w)
					w = x.parent.right
				}
				// Case 4
				w.color = x.parent.color
				x.parent.color = Black
				w.right.color = Black
				t.leftRotate(x.parent)
				x = t.root
			}
		} else {
			// Symmetric cases
			w := x.parent.left
			if w.color == Red {
				// Case 1
				w.color = Black
				x.parent.color = Red
				t.rightRotate(x.parent)
				w = x.parent.left
			}
			if w.right.color == Black && w.left.color == Black {
				// Case 2
				w.color = Red
				x = x.parent
			} else {
				if w.left.color == Black {
					// Case 3
					w.right.color = Black
					w.color = Red
					t.leftRotate(w)
					w = x.parent.left
				}
				// Case 4
				w.color = x.parent.color
				x.parent.color = Black
				w.left.color = Black
				t.rightRotate(x.parent)
				x = t.root
			}
		}
	}
	x.color = Black
}

// transplant replaces subtree rooted at u with subtree rooted at v
func (t *RBTree) transplant(u, v *RBNode) {
	if u.parent == t.nil {
		t.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}
	v.parent = u.parent
}

// minimum returns the node with minimum key in subtree rooted at x
func (t *RBTree) minimum(x *RBNode) *RBNode {
	for x.left != t.nil {
		x = x.left
	}
	return x
}

// InOrderTraversal performs an in-order traversal and calls the given function for each node
func (t *RBTree) InOrderTraversal(f func(key float64, value *Block)) {
	t.inOrderHelper(t.root, f)
}

// inOrderHelper is a helper function for in-order traversal
func (t *RBTree) inOrderHelper(node *RBNode, f func(key float64, value *Block)) {
	if node != t.nil {
		t.inOrderHelper(node.left, f)
		f(node.key, node.value)
		t.inOrderHelper(node.right, f)
	}
}

// Validate checks if the tree maintains Red-Black tree properties
// Returns an error if any property is violated
func (t *RBTree) Validate() error {
	// Property 1: Root is black
	if t.root != t.nil && t.root.color != Black {
		return fmt.Errorf("root is not black")
	}

	// Check other properties recursively
	_, err := t.validateNode(t.root)
	return err
}

// validateNode checks Red-Black properties recursively
// Returns the black height of the subtree
func (t *RBTree) validateNode(node *RBNode) (int, error) {
	if node == t.nil {
		return 1, nil
	}

	// Property 4: Red nodes have black children
	if node.color == Red {
		if node.left.color == Red {
			return 0, fmt.Errorf("red node has red left child")
		}
		if node.right.color == Red {
			return 0, fmt.Errorf("red node has red right child")
		}
	}

	// Recursively validate subtrees
	leftHeight, err := t.validateNode(node.left)
	if err != nil {
		return 0, err
	}

	rightHeight, err := t.validateNode(node.right)
	if err != nil {
		return 0, err
	}

	// Property 5: Same black height on all paths
	if leftHeight != rightHeight {
		return 0, fmt.Errorf("black height mismatch: left=%d, right=%d", leftHeight, rightHeight)
	}

	// Add 1 if current node is black
	if node.color == Black {
		return leftHeight + 1, nil
	}
	return leftHeight, nil
}
