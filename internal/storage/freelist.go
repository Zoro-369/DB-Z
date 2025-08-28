package storage

import (
    "encoding/binary"
    "github.com/MoB-369/DB-Z/internal/btree"
)

// LNode represents a linked list node for the free list
type LNode []byte

const FREE_LIST_HEADER = 8
const FREE_LIST_CAP = (btree.BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 8

// FreeList manages a linked list of free pages on disk
type FreeList struct {
    // callbacks for managing on-disk pages
    get func(uint64) []byte // read a page
    new func([]byte) uint64 // append a new page
    set func(uint64) []byte // update an existing page
    
    // persisted data in the meta page
    headPage uint64 // pointer to the list head node
    headSeq  uint64 // monotonic sequence number to index into the list head
    tailPage uint64
    tailSeq  uint64
    
    // in-memory states
    maxSeq uint64 // saved `tailSeq` to prevent consuming newly added items
}

// LNode methods for managing linked list node data
// For free list structure details, see [Free List Design](../docs/ARCHITECTURE.md#free-list-design)

// getNext returns the pointer to the next node
func (node LNode) getNext() uint64 {
    return binary.LittleEndian.Uint64(node[0:8])
}

// setNext sets the pointer to the next node
func (node LNode) setNext(next uint64) {
    binary.LittleEndian.PutUint64(node[0:8], next)
}

// getPtr returns the page pointer at the given index
func (node LNode) getPtr(idx int) uint64 {
    offset := FREE_LIST_HEADER + idx*8
    return binary.LittleEndian.Uint64(node[offset:])
}

// setPtr sets the page pointer at the given index
func (node LNode) setPtr(idx int, ptr uint64) {
    offset := FREE_LIST_HEADER + idx*8
    binary.LittleEndian.PutUint64(node[offset:], ptr)
}

// seq2idx converts a monotonic sequence number to array index
func seq2idx(seq uint64) int {
    return int(seq % FREE_LIST_CAP)
}

// PopHead removes and returns one item from the list head
// Returns 0 on failure (empty list or maxSeq reached)
func (fl *FreeList) PopHead() uint64 {
    ptr, head := flPop(fl)
    if head != 0 { // the empty head node is recycled
        fl.PushTail(head)
    }
    return ptr
}

// PushTail adds one item to the list tail
func (fl *FreeList) PushTail(ptr uint64) {
    flPush(fl, ptr)
}

// SetMaxSeq makes newly added items available for consumption
// This prevents consuming items that were just added in the current update
func (fl *FreeList) SetMaxSeq() {
    fl.maxSeq = fl.tailSeq
}

// flPop removes 1 item from the head node, and removes the head node if empty
func flPop(fl *FreeList) (ptr uint64, head uint64) {
    if fl.headSeq == fl.maxSeq {
        return 0, 0 // cannot advance
    }
    
    node := LNode(fl.get(fl.headPage))
    ptr = node.getPtr(seq2idx(fl.headSeq)) // get the item
    fl.headSeq++
    
    // move to the next node if the head node is empty
    if seq2idx(fl.headSeq) == 0 {
        head, fl.headPage = fl.headPage, node.getNext()
        assert_3(fl.headPage != 0, "free list should never be completely empty")
    }
    
    return ptr, head
}

// flPush appends an item to the tail node
func flPush(fl *FreeList, ptr uint64) {
    // add it to the tail node
    LNode(fl.set(fl.tailPage)).setPtr(seq2idx(fl.tailSeq), ptr)
    fl.tailSeq++
    
    // add a new tail node if it's full (the list is never empty)
    if seq2idx(fl.tailSeq) == 0 {
        // try to reuse from the list head
        next, head := flPop(fl) // may remove the head node
        if next == 0 {
            // or allocate a new node by appending
            next = fl.new(make([]byte, btree.BTREE_PAGE_SIZE))
        }
        
        // link to the new tail node
        LNode(fl.set(fl.tailPage)).setNext(next)
        fl.tailPage = next
        
        // also add the head node if it's removed
        if head != 0 {
            LNode(fl.set(fl.tailPage)).setPtr(0, head)
            fl.tailSeq++
        }
    }
}

// assert panics if condition is false
func assert_3(condition bool, message string) {
    if !condition {
        panic(message)
    }
}
