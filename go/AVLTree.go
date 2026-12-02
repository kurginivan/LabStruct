package main

type AVLNode struct {
	key         int
	height      int
	left, right *AVLNode
}

func avlHeight(node *AVLNode) int {
	if node == nil {
		return 0
	}
	return node.height
}

func avlBalanceFactor(node *AVLNode) int {
	if node == nil {
		return 0
	}
	return avlHeight(node.right) - avlHeight(node.left)
}

func updateAVLHeight(node *AVLNode) {
	left, right := avlHeight(node.left), avlHeight(node.right)
	if left > right {
		node.height = left + 1
	} else {
		node.height = right + 1
	}
}

func rotateAVLRight(root *AVLNode) *AVLNode {
	pivot := root.left
	root.left = pivot.right
	pivot.right = root
	updateAVLHeight(root)
	updateAVLHeight(pivot)
	return pivot
}

func rotateAVLLeft(root *AVLNode) *AVLNode {
	pivot := root.right
	root.right = pivot.left
	pivot.left = root
	updateAVLHeight(root)
	updateAVLHeight(pivot)
	return pivot
}

func balanceAVL(root *AVLNode) *AVLNode {
	updateAVLHeight(root)
	switch factor := avlBalanceFactor(root); {
	case factor > 1:
		if avlBalanceFactor(root.right) < 0 {
			root.right = rotateAVLRight(root.right)
		}
		return rotateAVLLeft(root)
	case factor < -1:
		if avlBalanceFactor(root.left) > 0 {
			root.left = rotateAVLLeft(root.left)
		}
		return rotateAVLRight(root)
	default:
		return root
	}
}

func insertAVL(root *AVLNode, key int) (*AVLNode, bool) {
	if root == nil {
		return &AVLNode{key: key, height: 1}, true
	}

	var inserted bool
	if key < root.key {
		root.left, inserted = insertAVL(root.left, key)
	} else if key > root.key {
		root.right, inserted = insertAVL(root.right, key)
	} else {
		return root, false
	}
	return balanceAVL(root), inserted
}

func minimumAVL(root *AVLNode) *AVLNode {
	for root.left != nil {
		root = root.left
	}
	return root
}

func removeAVL(root *AVLNode, key int) (*AVLNode, bool) {
	if root == nil {
		return nil, false
	}

	var removed bool
	if key < root.key {
		root.left, removed = removeAVL(root.left, key)
	} else if key > root.key {
		root.right, removed = removeAVL(root.right, key)
	} else {
		removed = true
		if root.left == nil {
			return root.right, true
		}
		if root.right == nil {
			return root.left, true
		}
		successor := minimumAVL(root.right)
		root.key = successor.key
		root.right, _ = removeAVL(root.right, successor.key)
	}
	return balanceAVL(root), removed
}

func searchAVL(root *AVLNode, key int) bool {
	for root != nil {
		if key == root.key {
			return true
		}
		if key < root.key {
			root = root.left
		} else {
			root = root.right
		}
	}
	return false
}

func avlValues(root *AVLNode) []int {
	values := []int{}
	var visit func(*AVLNode)
	visit = func(node *AVLNode) {
		if node == nil {
			return
		}
		visit(node.left)
		values = append(values, node.key)
		visit(node.right)
	}
	visit(root)
	return values
}
