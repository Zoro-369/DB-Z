package btree

import (
    "encoding/binary"
    "bytes"
)

const (
    BNODE_NODE = 1 // internal nodes with pointers
    BNODE_LEAF = 2 // leaf nodes with values
)

const (
    BTREE_PAGE_SIZE = 4096 // Maximum size for a node
    BTREE_MAX_KEY_SIZE = 1000
    BTREE_MAX_VAL_SIZE = 3000
)

// BNode represents a B+tree node as a byte array
type BNode []byte

// Node format:
// | type | nkeys | pointers | offsets | key-values | unused |
// | 2B   | 2B    | nkeys×8B | nkeys×2B| ...        |        |

// Header operations
func (node BNode) btype() uint16 {
    return binary.LittleEndian.Uint16(node[0:2])
}

func (node BNode) nkeys() uint16 {
    return binary.LittleEndian.Uint16(node[2:4])
}

func (node BNode) setHeader(btype uint16, nkeys uint16) {
    binary.LittleEndian.PutUint16(node[0:2], btype)
    binary.LittleEndian.PutUint16(node[2:4], nkeys)
}

// Pointer operations
func (node BNode) getPtr(idx uint16) uint64 {
    assert_2(idx < node.nkeys())
    pos := 4 + 8*idx
    return binary.LittleEndian.Uint64(node[pos:])
}

func (node BNode) setPtr(idx uint16, val uint64) {
    assert_2(idx < node.nkeys())
    pos := 4 + 8*idx
    binary.LittleEndian.PutUint64(node[pos:], val)
}

// Offset operations
func (node BNode) getOffset(idx uint16) uint16 {
    if idx == 0 {
        return 0
    }
    pos := 4 + 8*node.nkeys() + 2*(idx-1)
    return binary.LittleEndian.Uint16(node[pos:])
}

func (node BNode) setOffset(idx uint16, offset uint16) {
    if idx == 0 {
        return // first offset is always 0
    }
    pos := 4 + 8*node.nkeys() + 2*(idx-1)
    binary.LittleEndian.PutUint16(node[pos:], offset)
}

// Key-value position
func (node BNode) kvPos(idx uint16) uint16 {
    assert_2(idx <= node.nkeys())
    return 4 + 8*node.nkeys() + 2*node.nkeys() + node.getOffset(idx)
}

// Key-value operations
// Then the KV data is returned as a byte slice, after decoding their sizes.

// | key_size | val_size | key | val |
// |    2B    |    2B    | ... | ... |

func (node BNode) getKey(idx uint16) []byte {
    assert_2(idx < node.nkeys())
    pos := node.kvPos(idx)
    klen := binary.LittleEndian.Uint16(node[pos:])
    return node[pos+4:][:klen]
}

func (node BNode) getVal(idx uint16) []byte {
    assert_2(idx < node.nkeys())
    pos := node.kvPos(idx)
    klen := binary.LittleEndian.Uint16(node[pos+0:])
    vlen := binary.LittleEndian.Uint16(node[pos+2:])
    return node[pos+4+klen:][:vlen]
}

// Node size
func (node BNode) nbytes() uint16 {
    return node.kvPos(node.nkeys())
}



// Node construction
func nodeAppendKV(new BNode, idx uint16, ptr uint64, key []byte, val []byte) {
    // Set pointer
    new.setPtr(idx, ptr)
    
    // Set key-value
    pos := new.kvPos(idx)
    binary.LittleEndian.PutUint16(new[pos+0:], uint16(len(key)))
    binary.LittleEndian.PutUint16(new[pos+2:], uint16(len(val)))
    copy(new[pos+4:], key)
    copy(new[pos+4+uint16(len(key)):], val)
    
    // Update offset
    new.setOffset(idx+1, new.getOffset(idx)+4+uint16(len(key)+len(val)))
}

// Copy-on-write nodes
// Copy-on-write means no inplace updates; updates create new nodes instead. Example 1, node {"k1":"hi", "k2":"a", "k3":"hello"} is updated with "k2":"b":

// new := BNode(make([]byte, BTREE_PAGE_SIZE))
// new.setHeader(BNODE_LEAF, 3)
// nodeAppendKV(new, 0, 0, old.getKey(0), old.getVal(0))
// nodeAppendKV(new, 1, 0, []byte("k2"), []byte("b"))
// nodeAppendKV(new, 2, 0, old.getKey(2), old.getVal(2))

// Summary of creating B+tree nodes
// Nodes are immutable, we will only create new nodes from old nodes.
// To create a new node:
// Allocate a byte array.
// Set the number of keys with setHeader().
// Add each key in sort order with nodeAppendKV().
// nbytes() returns the number of bytes used by the node.

func nodeAppendRange(new BNode, old BNode, dstNew uint16, srcOld uint16, n uint16) {
    for i := uint16(0); i < n; i++ {
        dst, src := dstNew+i, srcOld+i
        nodeAppendKV(new, dst, old.getPtr(src), old.getKey(src), old.getVal(src))
    }
}

// Leaf Node operations
func leafInsert(new BNode, old BNode, idx uint16, key []byte, val []byte) {
    new.setHeader(BNODE_LEAF, old.nkeys()+1)
    nodeAppendRange(new, old, 0, 0, idx)
    nodeAppendKV(new, idx, 0, key, val)
    nodeAppendRange(new, old, idx+1, idx, old.nkeys()-idx)
}

func leafUpdate(new BNode, old BNode, idx uint16, key []byte, val []byte) {
    new.setHeader(BNODE_LEAF, old.nkeys())
    nodeAppendRange(new, old, 0, 0, idx)
    nodeAppendKV(new, idx, 0, key, val)
    nodeAppendRange(new, old, idx+1, idx+1, old.nkeys()-(idx+1))
}

func leafDelete(new BNode, old BNode, idx uint16) {
    new.setHeader(BNODE_LEAF, old.nkeys()-1)
    nodeAppendRange(new, old, 0, 0, idx)
    nodeAppendRange(new, old, idx, idx+1, old.nkeys()-(idx+1))
}

// Lookup functions: To find position to insert the new key while maintaining sorted order
// TODO: Make it faster using binary search.
func nodeLookupLE(node BNode, key []byte) uint16 {
    nkeys := node.nkeys()
    var found uint16 = 0

    for i := uint16(0); i < nkeys; i++ {
        cmp := bytes.Compare(node.getKey(i), key)
        if cmp <= 0 {
            found = i
        }
        if cmp > 0 {
            break
        }
    }

    return found
}


// Node splitting
func nodeSplit3(old BNode) (uint16, [3]BNode) {
    if old.nbytes() <= BTREE_PAGE_SIZE {
        old = old[:BTREE_PAGE_SIZE]
        return 1, [3]BNode{old}
    }
    
    left := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
    right := BNode(make([]byte, BTREE_PAGE_SIZE))
    nodeSplit2(left, right, old)
    
    if left.nbytes() <= BTREE_PAGE_SIZE {
        left = left[:BTREE_PAGE_SIZE]
        return 2, [3]BNode{left, right}
    }
    
    leftleft := BNode(make([]byte, BTREE_PAGE_SIZE))
    middle := BNode(make([]byte, BTREE_PAGE_SIZE))
    nodeSplit2(leftleft, middle, left)
    
    assert_2(leftleft.nbytes() <= BTREE_PAGE_SIZE)
    return 3, [3]BNode{leftleft, middle, right}
}

func nodeSplit2(left BNode, right BNode, old BNode) {
    assert_2(old.nkeys() >= 2)
    nleft := old.nkeys() / 2
    
    // Adjust split point to fit pages
    leftBytes := func() uint16 {
        return 4 + 8*nleft + 2*nleft + old.getOffset(nleft)
    }
    
    for leftBytes() > BTREE_PAGE_SIZE {
        nleft--
    }
    assert_2(nleft >= 1)
    
    rightBytes := func() uint16 {
        return old.nbytes() - leftBytes() + 4
    }
    
    for rightBytes() > BTREE_PAGE_SIZE {
        nleft++
    }
    assert_2(nleft < old.nkeys())
    
    nright := old.nkeys() - nleft
    left.setHeader(old.btype(), nleft)
    right.setHeader(old.btype(), nright)
    nodeAppendRange(left, old, 0, 0, nleft)
    nodeAppendRange(right, old, 0, nleft, nright)
    
    assert_2(right.nbytes() <= BTREE_PAGE_SIZE)
}

// nodeMerge merges two nodes into one
func nodeMerge(new BNode, left BNode, right BNode) {
    new.setHeader(left.btype(), left.nkeys()+right.nkeys())
    nodeAppendRange(new, left, 0, 0, left.nkeys())
    nodeAppendRange(new, right, left.nkeys(), 0, right.nkeys())
    assert_2(new.nbytes() <= BTREE_PAGE_SIZE)
}

// nodeReplace2Kid replaces 2 adjacent links with 1
func nodeReplace2Kid(new BNode, old BNode, idx uint16, ptr uint64, key []byte) {
    new.setHeader(BNODE_NODE, old.nkeys()-1)
    nodeAppendRange(new, old, 0, 0, idx)
    nodeAppendKV(new, idx, ptr, key, nil)
    nodeAppendRange(new, old, idx+1, idx+2, old.nkeys()-(idx+2))
}

// shouldMerge determines if the updated kid should be merged with a sibling
func shouldMerge(
    tree *BTree, node BNode, idx uint16, updated BNode,
) (int, BNode) {
    // Only merge if node is less than 1/4 full
    if updated.nbytes() > BTREE_PAGE_SIZE/4 {
        return 0, BNode{}
    }
    
    // Try merging with left sibling
    if idx > 0 {
        sibling := BNode(tree.get(node.getPtr(idx - 1)))
        merged := sibling.nbytes() + updated.nbytes() - HEADER
        if merged <= BTREE_PAGE_SIZE {
            return -1, sibling // left
        }
    }
    
    // Try merging with right sibling
    if idx+1 < node.nkeys() {
        sibling := BNode(tree.get(node.getPtr(idx + 1)))
        merged := sibling.nbytes() + updated.nbytes() - HEADER
        if merged <= BTREE_PAGE_SIZE {
            return +1, sibling // right
        }
    }
    
    return 0, BNode{} // no merge possible
}