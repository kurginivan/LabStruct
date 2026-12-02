package main

import (
	"math/rand"
	"sort"
	"testing"
)

func assertAVLValid(t *testing.T, root *AVLNode) {
	t.Helper()
	var validate func(*AVLNode, int64, int64) int
	validate = func(node *AVLNode, lower, upper int64) int {
		if node == nil {
			return 0
		}
		if int64(node.key) <= lower || int64(node.key) >= upper {
			t.Fatalf("key %d violates BST bounds (%d, %d)", node.key, lower, upper)
		}
		leftHeight := validate(node.left, lower, int64(node.key))
		rightHeight := validate(node.right, int64(node.key), upper)
		if difference := leftHeight - rightHeight; difference < -1 || difference > 1 {
			t.Fatalf("key %d is unbalanced: left=%d right=%d", node.key, leftHeight, rightHeight)
		}
		expectedHeight := leftHeight + 1
		if rightHeight > leftHeight {
			expectedHeight = rightHeight + 1
		}
		if node.height != expectedHeight {
			t.Fatalf("key %d has height %d, want %d", node.key, node.height, expectedHeight)
		}
		return expectedHeight
	}
	validate(root, -1<<63, 1<<63-1)
}

func TestAVLInsertDeleteMaintainsInvariants(t *testing.T) {
	root := (*AVLNode)(nil)
	values := make(map[int]bool)
	random := rand.New(rand.NewSource(2026))

	for i := 0; i < 5000; i++ {
		key := random.Intn(301) - 150
		if random.Intn(2) == 0 {
			var inserted bool
			root, inserted = insertAVL(root, key)
			if inserted == values[key] {
				t.Fatalf("insert(%d) returned %t with existing=%t", key, inserted, values[key])
			}
			values[key] = true
		} else {
			var removed bool
			root, removed = removeAVL(root, key)
			if removed != values[key] {
				t.Fatalf("remove(%d) returned %t with existing=%t", key, removed, values[key])
			}
			delete(values, key)
		}

		assertAVLValid(t, root)
		expected := make([]int, 0, len(values))
		for value := -150; value <= 150; value++ {
			if searchAVL(root, value) != values[value] {
				t.Fatalf("search(%d) disagrees with the reference set", value)
			}
			if values[value] {
				expected = append(expected, value)
			}
		}
		actual := avlValues(root)
		sort.Ints(expected)
		if len(actual) != len(expected) {
			t.Fatalf("tree has %d values, want %d", len(actual), len(expected))
		}
		for i := range actual {
			if actual[i] != expected[i] {
				t.Fatalf("in-order values %v, want %v", actual, expected)
			}
		}
	}
}

func TestAVLHandlesInt32Boundaries(t *testing.T) {
	root, inserted := insertAVL(nil, -1<<31)
	if !inserted {
		t.Fatal("minimum int32 key was not inserted")
	}
	root, inserted = insertAVL(root, 1<<31-1)
	if !inserted {
		t.Fatal("maximum int32 key was not inserted")
	}
	assertAVLValid(t, root)
	if !searchAVL(root, -1<<31) || !searchAVL(root, 1<<31-1) {
		t.Fatal("boundary key was not found")
	}
	root, removed := removeAVL(root, -1<<31)
	if !removed || searchAVL(root, -1<<31) {
		t.Fatal("minimum int32 key was not removed")
	}
	assertAVLValid(t, root)
}
