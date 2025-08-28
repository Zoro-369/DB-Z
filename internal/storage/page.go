package storage

import (
    "fmt"
    "syscall"
    "github.com/MoB-369/DB-Z/internal/btree"
    "golang.org/x/sys/unix"
)

// extendMmap extends the memory mapping to cover more file space
func extendMmap(db *KV, size int) error {
    if size <= db.mmap.total {
        return nil // enough range
    }
    
    // Exponential growth to avoid too many mappings
    alloc := max(db.mmap.total, 64<<20) // double the current address space
    for db.mmap.total+alloc < size {
        alloc *= 2 // still not enough?
    }
    
    chunk, err := syscall.Mmap(
        db.fd, int64(db.mmap.total), alloc,
        syscall.PROT_READ, syscall.MAP_SHARED, // read-only
    )
    if err != nil {
        return fmt.Errorf("mmap: %w", err)
    }
    
    db.mmap.total += alloc
    db.mmap.chunks = append(db.mmap.chunks, chunk)
    return nil
}

// writePages writes all pending pages to disk
func writePages(db *KV) error {
    // Calculate total size needed
    totalPages := int(db.page.flushed + db.page.nappend)
    size := totalPages * btree.BTREE_PAGE_SIZE
    
    // extend the mmap if needed
    if err := extendMmap(db, size); err != nil {
        return err
    }
    
    // Write updated pages
    for ptr, node := range db.page.updates {
        if ptr < db.page.flushed {
            // In-place update of existing page
            offset := int64(ptr * btree.BTREE_PAGE_SIZE)
            if _, err := syscall.Pwrite(db.fd, node, offset); err != nil {
                return fmt.Errorf("write existing page %d: %w", ptr, err)
            }
        } else {
            // New page (will be written with pwritev below)
            continue
        }
    }
    
    // Write new pages in batch if any
    if db.page.nappend > 0 {
        // Collect new pages in order
        newPages := make([][]byte, db.page.nappend)
        for i := uint64(0); i < db.page.nappend; i++ {
            ptr := db.page.flushed + i
            if node, ok := db.page.updates[ptr]; ok {
                newPages[i] = node
            } else {
                return fmt.Errorf("missing new page %d", ptr)
            }
        }
        
        // Write new pages
        offset := int64(db.page.flushed * btree.BTREE_PAGE_SIZE)
        if _, err := unix.Pwritev(db.fd, newPages, offset); err != nil {
            return fmt.Errorf("write new pages: %w", err)
        }
    }
    
    // Update counters and clear pending updates
    db.page.flushed += db.page.nappend
    db.page.nappend = 0
    
    // Clear the updates map but keep the allocation
    for k := range db.page.updates {
        delete(db.page.updates, k)
    }
    
    return nil
}

// max returns the maximum of two integers
func max(a, b int) int {
    if a > b {
        return a
    }   
    return b
}
