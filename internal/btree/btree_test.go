package btree

import (
    "bytes"
    "fmt"
    "math/rand"
    "testing"
    "github.com/stretchr/testify/assert"
    "unsafe"
)

// C represents a test container for B+tree with in-memory page simulation
type C struct {
    tree  BTree
    ref   map[string]string    // reference data for verification
    pages map[uint64]BNode // in-memory pages
}

// newC creates a new test container
func newC(t *testing.T) *C {
    pages := map[uint64]BNode{}
    return &C{
        tree: BTree{
            root: 0,
            get: func(ptr uint64) []byte {
                node, ok := pages[ptr]
                // check if ok == true
                assert.True(t, ok, "page not found: %d", ptr)
                return node
            },
            new: func(node []byte) uint64 {
                assert.True(t, BNode(node).nbytes() <= BTREE_PAGE_SIZE)
                ptr := uint64(uintptr(unsafe.Pointer(&node[0])))
                assert.True(t, pages[ptr] == nil, "page already exists: %d", ptr)
                pages[ptr] = node
                return ptr
            },
            del: func(ptr uint64) {
                assert.NotNil(t, pages[ptr], "deleting non-existent page: %d", ptr)
                delete(pages, ptr)
            },
        },
        ref:   map[string]string{},
        pages: pages,
    }
}
// var t *testing.T
// add inserts a key-value pair and updates reference data
func (c *C) add(t *testing.T,key string, val string) {
    err := c.tree.Insert([]byte(key), []byte(val))
    assert.NoError(t, err)
    c.ref[key] = val
}

// del removes a key and updates reference data
func (c *C) del(t *testing.T,key string) bool {
    deleted, err := c.tree.Delete([]byte(key))
    assert.NoError(t, err)
    if deleted {
        delete(c.ref, key)
    }
    return deleted
}

// verify checks tree structure and data consistency
func (c *C) verify(t *testing.T) {
    // Verify structure
    c.verifyStructure(t)
    
    // Verify data matches reference
    c.verifyData(t)
}

// verifyStructure validates B+tree structural properties
func (c *C) verifyStructure(t *testing.T) {
    if c.tree.root == 0 {
        assert.Empty(t, c.ref, "empty tree should have no reference data")
        return
    }
    
    c.verifyNode(t, c.tree.root, nil, nil)
}

// verifyNode recursively validates node properties
func (c *C) verifyNode(t *testing.T, ptr uint64, keyLo, keyHi []byte) {
    node := BNode(c.tree.get(ptr))
    
    // Check node size
    assert.LessOrEqual(t, int(node.nbytes()), BTREE_PAGE_SIZE)
    assert.GreaterOrEqual(t, node.nkeys(), uint16(1))
    
    // Check key ordering within node
    for i := uint16(1); i < node.nkeys(); i++ {
        key1 := node.getKey(i - 1)
        key2 := node.getKey(i)
        assert.True(t, bytes.Compare(key1, key2) <= 0, 
            "keys not in order: %s > %s", key1, key2)
    }
    
    // Check key bounds
    if keyLo != nil {
        firstKey := node.getKey(0)
        assert.True(t, bytes.Compare(keyLo, firstKey) <= 0,
            "first key %s violates lower bound %s", firstKey, keyLo)
    }
    if keyHi != nil {
        lastKey := node.getKey(node.nkeys() - 1)
        assert.True(t, bytes.Compare(lastKey, keyHi) < 0,
            "last key %s violates upper bound %s", lastKey, keyHi)
    }
    
    // Recursively verify internal nodes
    if node.btype() == BNODE_NODE {
        for i := uint16(0); i < node.nkeys(); i++ {
            childPtr := node.getPtr(i)
            childKeyLo := node.getKey(i)
            var childKeyHi []byte
            if i+1 < node.nkeys() {
                childKeyHi = node.getKey(i + 1)
            } else {
                childKeyHi = keyHi
            }
            c.verifyNode(t, childPtr, childKeyLo, childKeyHi)
        }
    }
}

// verifyData ensures all reference data exists in tree and vice versa
func (c *C) verifyData(t *testing.T) {
    // Check all reference keys exist in tree
    for key, expectedVal := range c.ref {
        actualVal, found := c.tree.Get([]byte(key))
        assert.True(t, found, "key not found in tree: %s", key)
        assert.Equal(t, expectedVal, string(actualVal), 
            "value mismatch for key %s", key)
    }
    
    // Check tree doesn't have extra keys
    allKeys := c.getAllKeys()
    assert.Equal(t, len(c.ref), len(allKeys), 
        "tree has different number of keys than reference")
    
    for _, key := range allKeys {
        _, exists := c.ref[string(key)]
        assert.True(t, exists, "tree has extra key: %s", key)
    }
}

// getAllKeys retrieves all keys from the tree
func (c *C) getAllKeys() [][]byte {
    if c.tree.root == 0 {
        return nil
    }
    
    var keys [][]byte
    c.collectKeys(c.tree.root, &keys)
    return keys
}

// collectKeys recursively collects all keys from the tree
func (c *C) collectKeys(ptr uint64, keys *[][]byte) {
    node := BNode(c.tree.get(ptr))
    
    if node.btype() == BNODE_LEAF {
        for i := uint16(0); i < node.nkeys(); i++ {
            key := node.getKey(i)
            if len(key) > 0 { // Skip sentinel value
                *keys = append(*keys, key)
            }
        }
    } else {
        for i := uint16(0); i < node.nkeys(); i++ {
            c.collectKeys(node.getPtr(i), keys)
        }
    }
}

// Test cases
func TestBTreeBasicOperations(t *testing.T) {
    c := newC(t)
    
    // Test insertion
    c.add(t,"key1", "val1")
    c.add(t,"key2", "val2")
    c.add(t,"key3", "val3")
    c.verify(t)
    
    // Test update
    c.add(t,"key2", "updated_val2")
    c.verify(t)
    
    // Test deletion
    deleted := c.del(t,"key2")
    assert.True(t, deleted)
    c.verify(t)
    
    // Test delete non-existent
    deleted = c.del(t,"nonexistent")
    assert.False(t, deleted)
    c.verify(t)
}

func TestBTreeManyOperations(t *testing.T) {
    c := newC(t)
    
    // Insert many keys
    for i := 0; i < 1000; i++ {
        key := fmt.Sprintf("key%04d", i)
        val := fmt.Sprintf("val%04d", i)
        c.add(t,key, val)
    }
    c.verify(t)
    
    // Delete every other key
    for i := 0; i < 1000; i += 2 {
        key := fmt.Sprintf("key%04d", i)
        deleted := c.del(t,key)
        assert.True(t, deleted)
    }
    c.verify(t)
    
    // Insert some back
    for i := 0; i < 1000; i += 4 {
        key := fmt.Sprintf("key%04d", i)
        val := fmt.Sprintf("newval%04d", i)
        c.add(t,key, val)
    }
    c.verify(t)
}



func TestBTreeRandomOperations(t *testing.T) {
    c := newC(t)

    // Create local, reproducible random generator
    r := rand.New(rand.NewSource(42))

    keys := make([]string, 0)

    for i := 0; i < 2000; i++ {
        if len(keys) == 0 || r.Float32() < 0.7 {
            // Insert
            key := fmt.Sprintf("key%06d", r.Intn(10000))
            val := fmt.Sprintf("val%06d", r.Intn(10000))
            c.add(t, key, val)
            keys = append(keys, key)
        } else {
            // Delete random key
            idx := r.Intn(len(keys))
            key := keys[idx]
            deleted := c.del(t, key)
            if deleted {
                keys = append(keys[:idx], keys[idx+1:]...)
            }
        }

        if i%100 == 0 {
            c.verify(t)
        }
    }

    c.verify(t)
}


func TestBTreeEdgeCases(t *testing.T) {
    // Test empty tree
    c := newC(t)
    c.verify(t)
    
    // Delete from empty tree
    deleted := c.del(t,"nonexistent")
    assert.False(t, deleted)
    c.verify(t)
    
    // Single key
    c.add(t,"single", "value")
    c.verify(t)
    
    // Delete single key
    deleted = c.del(t,"single")
    assert.True(t, deleted)
    c.verify(t)
    
}
