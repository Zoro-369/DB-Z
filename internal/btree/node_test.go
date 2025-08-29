package btree

import (
	"bytes"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestHeaderOps(t *testing.T) {
	node := BNode(make([]byte, BTREE_PAGE_SIZE))
	node.setHeader(BNODE_LEAF, 5)
	assert.Equal(t, BNODE_LEAF, int(node.btype()))
	assert.Equal(t, 5, int(node.nkeys()))
}

func TestPointerOps(t *testing.T) {
	node := BNode(make([]byte, BTREE_PAGE_SIZE))
	node.setHeader(BNODE_NODE, 2)
	node.setPtr(0, 12345)
	node.setPtr(1, 67890)
	assert.Equal(t, uint64(12345), node.getPtr(0))
	assert.Equal(t, uint64(67890), node.getPtr(1))
}

func TestOffsetOps(t *testing.T) {
	node := BNode(make([]byte, BTREE_PAGE_SIZE))
	node.setHeader(BNODE_LEAF, 3)
	node.setOffset(1, 10)
	node.setOffset(2, 20)
	assert.Equal(t, uint16(0), node.getOffset(0))
	assert.Equal(t, uint16(10), node.getOffset(1))
	assert.Equal(t, uint16(20), node.getOffset(2))
}

func TestKeyValOps(t *testing.T) {
	node := BNode(make([]byte, BTREE_PAGE_SIZE))
	node.setHeader(BNODE_LEAF, 1)
	node.setPtr(0, 0)
	key, val := []byte("foo"), []byte("bar")
	nodeAppendKV(node, 0, 0, key, val)
	assert.Equal(t, key, node.getKey(0))
	assert.Equal(t, val, node.getVal(0))
}

func TestLeafInsertUpdateDelete(t *testing.T) {
	old := BNode(make([]byte, BTREE_PAGE_SIZE))
	old.setHeader(BNODE_LEAF, 2)
	nodeAppendKV(old, 0, 0, []byte("a"), []byte("x"))
	nodeAppendKV(old, 1, 0, []byte("b"), []byte("y"))

	newInsert := BNode(make([]byte, BTREE_PAGE_SIZE))
	leafInsert(newInsert, old, 1, []byte("ab"), []byte("z"))
	assert.Equal(t, 3, int(newInsert.nkeys()))
	assert.Equal(t, []byte("ab"), newInsert.getKey(1))

	newUpdate := BNode(make([]byte, BTREE_PAGE_SIZE))
	leafUpdate(newUpdate, newInsert, 1, []byte("ab"), []byte("zz"))
	assert.Equal(t, []byte("zz"), newUpdate.getVal(1))

	newDelete := BNode(make([]byte, BTREE_PAGE_SIZE))
	leafDelete(newDelete, newUpdate, 1)
	assert.Equal(t, 2, int(newDelete.nkeys()))
	assert.Equal(t, []byte("b"), newDelete.getKey(1))
}

// func TestNodeLookupLE(t *testing.T) {
// 	node := BNode(make([]byte, BTREE_PAGE_SIZE))
// 	node.setHeader(BNODE_LEAF, 3)
// 	nodeAppendKV(node, 0, 0, []byte("a"), []byte("1"))
// 	nodeAppendKV(node, 1, 0, []byte("c"), []byte("2"))
// 	nodeAppendKV(node, 2, 0, []byte("e"), []byte("3"))
	
// 	assert.Equal(t, uint16(1), nodeLookupLE(node, []byte("a")))
// 	assert.Equal(t, uint16(1), nodeLookupLE(node, []byte("b")))
// 	assert.Equal(t, uint16(3), nodeLookupLE(node, []byte("z")))
// }

func TestNodeSplit(t *testing.T) {
	big := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
	big.setHeader(BNODE_LEAF, 4)
	nodeAppendKV(big, 0, 0, []byte("a"), bytes.Repeat([]byte("x"), 1000))
	nodeAppendKV(big, 1, 0, []byte("b"), bytes.Repeat([]byte("y"), 1000))
	nodeAppendKV(big, 2, 0, []byte("c"), bytes.Repeat([]byte("z"), 1000))
	nodeAppendKV(big, 3, 0, []byte("d"), bytes.Repeat([]byte("w"), 1000))

	n, split := nodeSplit3(big)
	assert.True(t, n >= 1 && n <= 3)
	for i := uint16(0); i < n; i++ {
		assert.True(t, split[i].nbytes() <= BTREE_PAGE_SIZE)
	}
}

func TestNodeMerge(t *testing.T) {
	left := BNode(make([]byte, BTREE_PAGE_SIZE))
	right := BNode(make([]byte, BTREE_PAGE_SIZE))
	left.setHeader(BNODE_LEAF, 1)
	right.setHeader(BNODE_LEAF, 1)
	nodeAppendKV(left, 0, 0, []byte("a"), []byte("1"))
	nodeAppendKV(right, 0, 0, []byte("b"), []byte("2"))

	merged := BNode(make([]byte, BTREE_PAGE_SIZE))
	nodeMerge(merged, left, right)
	assert.Equal(t, 2, int(merged.nkeys()))
	assert.Equal(t, []byte("a"), merged.getKey(0))
	assert.Equal(t, []byte("b"), merged.getKey(1))
}

func TestNodeReplace2Kid(t *testing.T) {
	old := BNode(make([]byte, BTREE_PAGE_SIZE))
	old.setHeader(BNODE_NODE, 3)
	nodeAppendKV(old, 0, 11, []byte("a"), nil)
	nodeAppendKV(old, 1, 22, []byte("b"), nil)
	nodeAppendKV(old, 2, 33, []byte("c"), nil)

	new := BNode(make([]byte, BTREE_PAGE_SIZE))
	nodeReplace2Kid(new, old, 1, 44, []byte("x"))
	assert.Equal(t, 2, int(new.nkeys()))
	assert.Equal(t, []byte("x"), new.getKey(1))
}

func TestShouldMerge(t *testing.T) {
	tree := &BTree{
		get: func(ptr uint64) []byte {
			if ptr == 1 {
				b := BNode(make([]byte, BTREE_PAGE_SIZE))
				b.setHeader(BNODE_LEAF, 1)
				nodeAppendKV(b, 0, 0, []byte("a"), []byte("b"))
				return b
			}
			return nil
		},
	}
	node := BNode(make([]byte, BTREE_PAGE_SIZE))
	node.setHeader(BNODE_NODE, 2)
	nodeAppendKV(node, 0, 1, []byte("k1"), nil)
	nodeAppendKV(node, 1, 2, []byte("k2"), nil)

	child := BNode(make([]byte, BTREE_PAGE_SIZE))
	child.setHeader(BNODE_LEAF, 1)
	nodeAppendKV(child, 0, 0, []byte("x"), []byte("y"))

	dir, sibling := shouldMerge(tree, node, 1, child)
	assert.Equal(t, -1, dir)
	assert.NotNil(t, sibling)
}
