package storage

import (
    "github.com/MoB-369/DB-Z/internal/btree"
    "os"
    "syscall"
)

// KV represents a key-value store with page recycling capabilities
type KV struct {
    Path string // file name
    // internals
    fd   int    
    tree btree.BTree
    free FreeList // added for page recycling
    
    // memory mapping for file access
    mmap struct {
        total  int      // mmap size, can be larger than the file size
        chunks [][]byte // multiple mmaps, can be non-continuous
    }
    
    // page management with reuse support
    page struct {
        flushed uint64            // database size in number of pages
        nappend uint64            // number of pages to be appended
        updates map[uint64][]byte // pending updates, including appended pages
    }
    
    // error recovery
    failed bool // Did the last update fail?
}

// Open opens or creates a database file with free list support
func (db *KV) Open() error {
    // Create or open the file with proper synchronization
    fd, err := createFileSync(db.Path)
    if err != nil {
        return err
    }
    db.fd = fd
    
    // Initialize page updates map
    db.page.updates = make(map[uint64][]byte)
    
    // Get file size
    stat, err := os.Stat(db.Path)
    if err != nil {
        syscall.Close(db.fd)
        return err
    }
    
    // Initialize memory mapping
    if err := db.initMmap(stat.Size()); err != nil {
        syscall.Close(db.fd)
        return err
    }
    
    // Read root and free list from meta page
    if err := readRoot(db, stat.Size()); err != nil {
        db.closeMmap()
        syscall.Close(db.fd)
        return err
    }
    
    // Set up B+tree callbacks
    // db.tree.get = db.pageRead      // read a page
    // db.tree.new = db.pageAlloc     // (updated) reuse from free list or append
    // db.tree.del = db.free.PushTail // (updated) freed pages go to the free list
    
    // Set up free list callbacks
    db.free.get = db.pageRead      // read a page
    db.free.new = db.pageAppend    // append a page
    db.free.set = db.pageWrite     // (new) in-place updates
    
    return nil
}

// pageAlloc allocates a new page, trying free list first
// BTree.new callback - allocate a new page
func (db *KV) pageAlloc(node []byte) uint64 {
    if ptr := db.free.PopHead(); ptr != 0 { // try the free list
        db.page.updates[ptr] = node
        return ptr
    }
    return db.pageAppend(node) // append new page
}

// pageWrite returns a writable page copy to capture in-place updates
// FreeList.set callback - update an existing page
func (db *KV) pageWrite(ptr uint64) []byte {
    if node, ok := db.page.updates[ptr]; ok {
        return node // pending update
    }
    node := make([]byte, btree.BTREE_PAGE_SIZE)
    copy(node, db.pageReadFile(ptr)) // initialized from the file
    db.page.updates[ptr] = node
    return node
}

// pageRead reads a page, checking pending updates first
// BTree.get callback - read a page
func (db *KV) pageRead(ptr uint64) []byte {
    if node, ok := db.page.updates[ptr]; ok {
        return node // pending update
    }
    return db.pageReadFile(ptr)
}

// pageReadFile reads a page directly from file (via mmap)
func (db *KV) pageReadFile(ptr uint64) []byte {
    start := uint64(0)
    for _, chunk := range db.mmap.chunks {
        end := start + uint64(len(chunk))/btree.BTREE_PAGE_SIZE
        if ptr < end {
            offset := btree.BTREE_PAGE_SIZE * (ptr - start)
            return chunk[offset : offset+btree.BTREE_PAGE_SIZE]
        }
        start = end
    }
    panic("bad ptr")
}

// pageAppend allocates a new page by appending to the file
func (db *KV) pageAppend(node []byte) uint64 {
    ptr := db.page.flushed + db.page.nappend
    db.page.updates[ptr] = node
    db.page.nappend++
    return ptr
}

// Rest of the methods remain the same as Chapter 6...
// Get, Set, Del, Close methods unchanged
func (db *KV) Get(key []byte) ([]byte, bool) {
    return db.tree.Get(key)
}

func (db *KV) Set(key []byte, val []byte) error {
    meta := saveMeta(db) // save the in-memory state
    if err := db.tree.Insert(key, val); err != nil {
        return err
    }
    return updateOrRevert(db, meta)
}

func (db *KV) Del(key []byte) (bool, error) {
    meta := saveMeta(db) // save the in-memory state
    deleted, err := db.tree.Delete(key)
    if err != nil {
        return false, err
    }
    if !deleted {
        return false, nil
    }
    return deleted, updateOrRevert(db, meta)
}

func (db *KV) Close() error {
    if err := db.closeMmap(); err != nil {
        return err
    }
    return syscall.Close(db.fd)
}

// initMmap and closeMmap remain the same as Chapter 6...
func (db *KV) initMmap(fileSize int64) error {
    if fileSize == 0 {
        return nil
    }
    size := int(fileSize)
    return extendMmap(db, size)
}

func (db *KV) closeMmap() error {
    for _, chunk := range db.mmap.chunks {
        if err := syscall.Munmap(chunk); err != nil {
            return err
        }
    }
    db.mmap.chunks = nil
    db.mmap.total = 0
    return nil
}
