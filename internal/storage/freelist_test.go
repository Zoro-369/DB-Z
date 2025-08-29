package storage

import (
    "testing"
    "github.com/MoB-369/DB-Z/internal/btree"
    "github.com/stretchr/testify/assert"
)

func TestFreeListBasic(t *testing.T) {
    // Create a mock free list for testing
    pages := make(map[uint64][]byte)
    nextPtr := uint64(1)
    
    fl := &FreeList{
        get: func(ptr uint64) []byte {
            return pages[ptr]
        },
        new: func(node []byte) uint64 {
            ptr := nextPtr
            nextPtr++
            pages[ptr] = node
            return ptr
        },
        set: func(ptr uint64) []byte {
            if pages[ptr] == nil {
                pages[ptr] = make([]byte, btree.BTREE_PAGE_SIZE)
            }
            return pages[ptr]
        },
        headPage: 1,
        tailPage: 1,
        headSeq:  0,
        tailSeq:  0,
        maxSeq:   0,
    }
    
    // Initialize the first node
    pages[1] = make([]byte, btree.BTREE_PAGE_SIZE)
    
    // Test push and pop
    fl.PushTail(100)
    fl.PushTail(200)
    fl.PushTail(300)
    
    // Make items available for consumption
    fl.SetMaxSeq()
    
    // Pop items
    ptr := fl.PopHead()
    assert.Equal(t, uint64(100), ptr)
    
    ptr = fl.PopHead()
    assert.Equal(t, uint64(200), ptr)
    
    ptr = fl.PopHead()
    assert.Equal(t, uint64(300), ptr)
    
    // Should be empty now
    ptr = fl.PopHead()
    assert.Equal(t, uint64(0), ptr)
}

// func TestFreeListNodeWrapping(t *testing.T) {
//     pages := make(map[uint64][]byte)
//     nextPtr := uint64(1)
    
//     fl := &FreeList{
//         get: func(ptr uint64) []byte {
//             return pages[ptr]
//         },
//         new: func(node []byte) uint64 {
//             ptr := nextPtr
//             nextPtr++
//             pages[ptr] = node
//             return ptr
//         },
//         set: func(ptr uint64) []byte {
//             if pages[ptr] == nil {
//                 pages[ptr] = make([]byte, btree.BTREE_PAGE_SIZE)
//             }
//             return pages[ptr]
//         },
//         headPage: 1,
//         tailPage: 1,
//         headSeq:  0,
//         tailSeq:  0,
//         maxSeq:   0,
//     }
    
//     // Initialize the first node
//     pages[1] = make([]byte, btree.BTREE_PAGE_SIZE)
    
//     // Fill up more than one node
//     const FREE_LIST_CAP = (btree.BTREE_PAGE_SIZE - 8) / 8
//     for i := 0; i < FREE_LIST_CAP+10; i++ {
//         fl.PushTail(uint64(100 + i))
//     }
    
//     // Should have created multiple nodes
//     assert.True(t, len(pages) > 1, "should have multiple nodes")
    
//     // Make items available
//     fl.SetMaxSeq()
    
//     // Pop items and verify order
//     for i := 0; i < FREE_LIST_CAP+10; i++ {
//         ptr := fl.PopHead()
//         assert.Equal(t, uint64(100+i), ptr, "items should be in FIFO order")
//     }
// }
