package storage

import (
    "fmt"
    "os"
    "path"
    "syscall"
)

// createFileSync creates a file with proper directory synchronization
func createFileSync(file string) (int, error) {
    // obtain the directory fd
    flags := os.O_RDONLY | syscall.O_DIRECTORY
    dirfd, err := syscall.Open(path.Dir(file), flags, 0o644)
    if err != nil {
        return -1, fmt.Errorf("open directory: %w", err)
    }
    defer syscall.Close(dirfd)
    
    // open or create the file
    flags = os.O_RDWR | os.O_CREATE
    fd, err := syscall.Openat(dirfd, path.Base(file), flags, 0o644)
    if err != nil {
        return -1, fmt.Errorf("open file: %w", err)
    }
    
    // fsync the directory to ensure file creation is persistent
    if err = syscall.Fsync(dirfd); err != nil {
        _ = syscall.Close(fd) // may leave an empty file
        return -1, fmt.Errorf("fsync directory: %w", err)
    }
    
    return fd, nil
}

// updateFile implements the two-phase update mechanism with free list
func updateFile(db *KV) error {
    // 1. Write new nodes.
    if err := writePages(db); err != nil {
        return err
    }
    
    // 2. fsync to enforce the order between 1 and 3.
    if err := syscall.Fsync(db.fd); err != nil {
        return err
    }
    
    // 3. Update the root pointer and free list state atomically.
    if err := updateRoot(db); err != nil {
        return err
    }
    
    // 4. fsync to make everything persistent.
    if err := syscall.Fsync(db.fd); err != nil {
        return err
    }
    
    // 5. prepare the free list for the next update
    db.free.SetMaxSeq()
    
    return nil
}

// updateOrRevert performs update with error recovery
func updateOrRevert(db *KV, meta []byte) error {
    // ensure the on-disk meta page matches the in-memory one after an error
    if db.failed {
        // write and fsync the previous meta page
        if _, err := syscall.Pwrite(db.fd, meta, 0); err != nil {
            return fmt.Errorf("recovery write meta page: %w", err)
        }
        if err := syscall.Fsync(db.fd); err != nil {
            return fmt.Errorf("recovery fsync meta page: %w", err)
        }
        db.failed = false
    }
    
    // 2-phase update
    err := updateFile(db)
    
    // revert on error
    if err != nil {
        // the on-disk meta page is in an unknown state;
        // mark it to be rewritten on later recovery.
        db.failed = true
        
        // the in-memory states can be reverted immediately to allow reads
        loadMeta(db, meta)
        
        // clear pending updates
        for k := range db.page.updates {
            delete(db.page.updates, k)
        }
        db.page.nappend = 0
    }
    
    return err
}
