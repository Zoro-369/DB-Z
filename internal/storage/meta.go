package storage

import (
    "encoding/binary"
    "fmt"
    "github.com/MoB-369/DB-Z/internal/btree"
    "syscall"
)

const DB_SIG = "BuildYourOwnDB07" // updated signature for chapter 7

// Extended meta page format:
// | sig | root_ptr | page_used | head_page | head_seq | tail_page | tail_seq |
// | 16B |    8B    |     8B    |     8B    |    8B    |     8B    |    8B    |
const META_PAGE_SIZE = 56

// saveMeta serializes the current database state to meta page format
func saveMeta(db *KV) []byte {
    var data [META_PAGE_SIZE]byte
    copy(data[:16], []byte(DB_SIG))
    // binary.LittleEndian.PutUint64(data[16:], db.tree.root)
    binary.LittleEndian.PutUint64(data[24:], db.page.flushed)
    binary.LittleEndian.PutUint64(data[32:], db.free.headPage)
    binary.LittleEndian.PutUint64(data[40:], db.free.headSeq)
    binary.LittleEndian.PutUint64(data[48:], db.free.tailPage)
    binary.LittleEndian.PutUint64(data[56:], db.free.tailSeq)
    return data[:]
}

// loadMeta deserializes meta page data into database state
func loadMeta(db *KV, data []byte) {
    // db.tree.root = binary.LittleEndian.Uint64(data[16:])
    db.page.flushed = binary.LittleEndian.Uint64(data[24:])
    db.free.headPage = binary.LittleEndian.Uint64(data[32:])
    db.free.headSeq = binary.LittleEndian.Uint64(data[40:])
    db.free.tailPage = binary.LittleEndian.Uint64(data[48:])
    db.free.tailSeq = binary.LittleEndian.Uint64(data[56:])
}

// readRoot reads and validates the meta page from file
func readRoot(db *KV, fileSize int64) error {
    if fileSize == 0 { // empty file
        // reserve 2 pages: the meta page and a free list node
        db.page.flushed = 2
        // add an initial node to the free list so it's never empty
        db.free.headPage = 1 // the 2nd page
        db.free.tailPage = 1
        db.free.headSeq = 0
        db.free.tailSeq = 0
        db.free.maxSeq = 0
        return nil // the meta page will be written in the 1st update
    }
    
    // Ensure we have at least one page mapped
    if len(db.mmap.chunks) == 0 {
        return fmt.Errorf("no memory mapping available")
    }
    
    // read the meta page
    data := db.mmap.chunks[0][:META_PAGE_SIZE]
    
    // verify signature
    if string(data[:16]) != DB_SIG {
        return fmt.Errorf("invalid database signature")
    }
    
    // load metadata
    loadMeta(db, data)
    
    // verify page count doesn't exceed file size
    expectedSize := int64(db.page.flushed * btree.BTREE_PAGE_SIZE)
    if expectedSize > fileSize {
        return fmt.Errorf("invalid page count: expected %d, file size %d", 
            expectedSize, fileSize)
    }
    
    // Initialize free list maxSeq
    db.free.maxSeq = db.free.tailSeq
    
    return nil
}

// updateRoot atomically updates the root pointer and free list state in the meta page
func updateRoot(db *KV) error {
    if _, err := syscall.Pwrite(db.fd, saveMeta(db), 0); err != nil {
        return fmt.Errorf("write meta page: %w", err)
    }
    return nil
}
