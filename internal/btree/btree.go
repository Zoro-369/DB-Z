package btree
        
import (
	"bytes"
	"fmt"
)

const HEADER = 4

type BTree struct {
    root uint64                    // root pointer (page number)
    get  func(uint64) []byte      // read a page
    new  func([]byte) uint64      // allocate a new page
    del  func(uint64)             // deallocate a page
}

// checklimit validates key and value size constraints

func checkLimit(key []byte, val []byte) error{
    if len(key) > BTREE_MAX_KEY_SIZE{
        return fmt.Errorf("key too large: %d bytes (max: %d)", len(key), BTREE_MAX_KEY_SIZE)
    }
    if len(val) > BTREE_MAX_VAL_SIZE{
        return fmt.Errorf("value too large: %d bytes (max: %d)", len(val), BTREE_MAX_VAL_SIZE)
    }
    return nil
}

// Tree insertion
func (tree *BTree) Insert(key []byte, val []byte) error {

    // 1. Check the length limit imposed by the node format
    if err := checkLimit(key,val); err != nil{
        return err //the only way for an update to fail
    }

    // 2. Create the first node if tree is empty
    if tree.root == 0 {
        // Create root node
        root := BNode(make([]byte, BTREE_PAGE_SIZE))
        root.setHeader(BNODE_LEAF, 2)
        // A dummy key (sentinel value) makes the tree cover the whole key space
        // This ensures a lookup can always find a containing node
        nodeAppendKV(root, 0, 0, nil, nil)
        nodeAppendKV(root,1,0,key,val)
        tree.root = tree.new(root)
        return nil
    }

    // 3. Insert the key
    
    node := treeInsert(tree,tree.get(tree.root),key,val)

    // 4. Grow the tree if root is split
    nsplit,split := nodeSplit3(node)
    tree.del(tree.root)
    
    
    if nsplit > 1 {
        // The root was split add a new level
        root := BNode(make([]byte, BTREE_PAGE_SIZE))
        root.setHeader(BNODE_NODE, nsplit)
        for i, knode := range split[:nsplit] {
            ptr,key := tree.new(knode), knode.getKey(0)
            nodeAppendKV(root, uint16(i), ptr, key, nil)
        }
        tree.root = tree.new(root)
    } else {
        tree.root = tree.new(split[0])
    }

    return nil
}

func treeInsert(tree *BTree, node BNode, key []byte, val []byte) BNode {
    new := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
    idx := nodeLookupLE(node, key)
    
    switch node.btype() {
    case BNODE_LEAF:
        if bytes.Equal(key, node.getKey(idx)) {
            leafUpdate(new, node, idx, key, val)
        } else {
            leafInsert(new, node, idx+1, key, val)
        }
    case BNODE_NODE:
        kptr := node.getPtr(idx)
        knode := treeInsert(tree, BNode(tree.get(kptr)), key, val)
        tree.del(kptr)
        
        nsplit, split := nodeSplit3(knode)
        nodeReplaceKidN(tree, new, node, idx, split[:nsplit]...)
    }
    
    return new
}

// treeDelete deletes a key from the tree
func treeDelete(tree *BTree, node BNode, key []byte) BNode{
    idx := nodeLookupLE(node,key)

    switch node.btype(){
        case BNODE_LEAF:
            if !bytes.Equal(key,node.getKey(idx)){
                return BNode{} //not found
            }

            // Delete from leaf
            new := BNode(make([]byte,BTREE_PAGE_SIZE))
            leafDelete(new,node,idx)
            return new
        case BNODE_NODE:
            return nodeDelete(tree,node,idx,key)
        default:
            panic("bad node type")

    }

}

// nodeDelete deletes a key from an internal node

func nodeDelete(tree *BTree, node BNode,idx uint16, key []byte) BNode{
    // Recurse into the kid
    kptr := node.getPtr(idx)
    updated := treeDelete(tree,tree.get(kptr),key)

    if len(updated) == 0{
        return BNode{} // not found
    }
    tree.del(kptr)

    // Check for merging
    new := BNode(make([]byte,BTREE_PAGE_SIZE))
    mergeDir,sibling := shouldMerge(tree,node,idx,updated)

    switch{
    case mergeDir < 0: // merge with left sibling
        merged := BNode(make([]byte,BTREE_PAGE_SIZE))
        nodeMerge(merged,sibling,updated)
        tree.del(node.getPtr(idx-1))
        nodeReplace2Kid(new,node,idx-1,tree.new(merged),merged.getKey(0))
    
    case mergeDir > 0: // merge with right sibling
        merged := BNode(make([]byte, BTREE_PAGE_SIZE))
        nodeMerge(merged, updated, sibling)
        tree.del(node.getPtr(idx + 1))
        nodeReplace2Kid(new, node, idx, tree.new(merged), merged.getKey(0))

    case mergeDir == 0 && updated.nkeys() == 0:
        // 1 empty child but no sibling
        assert_2(node.nkeys() == 1 && idx == 0)
        new.setHeader(BNODE_NODE, 0) // the parent becomes empty too
        
    case mergeDir == 0 && updated.nkeys() > 0: // no merge
        nodeReplaceKidN(tree, new, node, idx, updated)
    }

    return new
}





func nodeReplaceKidN(tree *BTree, new BNode, old BNode, idx uint16, kids ...BNode) {
    inc := uint16(len(kids))
    new.setHeader(BNODE_NODE, old.nkeys()+inc-1)
    
    nodeAppendRange(new, old, 0, 0, idx)
    for i, node := range kids {
        nodeAppendKV(new, idx+uint16(i), tree.new(node), node.getKey(0), nil)
    }
    nodeAppendRange(new, old, idx+inc, idx+1, old.nkeys()-(idx+1))
}

// Get retrieves a value by key
func (tree *BTree) Get(key []byte) ([]byte, bool) {
    if tree.root == 0 {
        return nil, false
    }
    
    node := BNode(tree.get(tree.root))
    for {
        idx := nodeLookupLE(node, key)
        
        switch node.btype() {
        case BNODE_LEAF:
            if bytes.Equal(key, node.getKey(idx)) {
                return node.getVal(idx), true
            }
            return nil, false
            
        case BNODE_NODE:
            node = BNode(tree.get(node.getPtr(idx)))
            
        default:
            panic("bad node type")
        }
    }
}

// Delete removes a key from the BTree and returns whether the key was found.
func (bt *BTree) Delete(key []byte) (bool, error) {
    if bt.root == 0 {
        return false, nil // tree is empty
    }

    // Start deletion from the root node
    root := BNode(bt.get(bt.root))
    updated := treeDelete(bt, root, key)

    if len(updated) == 0 {
        return false, nil // key not found
    }

    bt.del(bt.root)

    // Shrink the tree if needed
    switch updated.btype() {
    case BNODE_LEAF:
        if updated.nkeys() == 0 {
            bt.root = 0 // tree is now empty
        } else {
            bt.root = bt.new(updated)
        }

    case BNODE_NODE:
        if updated.nkeys() == 1 {
            // Only one child left → promote it as the new root
            childPtr := updated.getPtr(0)
            bt.root = childPtr
        } else {
            bt.root = bt.new(updated)
        }

    default:
        panic("unexpected node type after deletion")
    }

    return true, nil
}
