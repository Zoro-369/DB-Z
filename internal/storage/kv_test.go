package storage

import (
    "fmt"
    "os"
    "path/filepath"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// ... existing tests remain the same ...

func TestKVPageReuse(t *testing.T) {
    dbPath := filepath.Join(t.TempDir(), "reuse.db")
    
    db := &KV{Path: dbPath}
    err := db.Open()
    require.NoError(t, err)
    defer db.Close()
    
    // Add many keys to create multiple pages
    for i := 0; i < 500; i++ {
        key := fmt.Sprintf("key%04d", i)
        value := fmt.Sprintf("value%04d", i)
        err = db.Set([]byte(key), []byte(value))
        require.NoError(t, err)
    }
    
    // Get file size after insertions
    stat1, err := os.Stat(dbPath)
    require.NoError(t, err)
    size1 := stat1.Size()
    
    // Delete many keys to free pages
    for i := 0; i < 400; i++ {
        key := fmt.Sprintf("key%04d", i)
        deleted, err := db.Del([]byte(key))
        require.NoError(t, err)
        assert.True(t, deleted)
    }
    
    // Add new keys that should reuse freed pages
    for i := 0; i < 400; i++ {
        key := fmt.Sprintf("newkey%04d", i)
        value := fmt.Sprintf("newvalue%04d", i)
        err = db.Set([]byte(key), []byte(value))
        require.NoError(t, err)
    }
    
    // Get file size after reuse
    stat2, err := os.Stat(dbPath)
    require.NoError(t, err)
    size2 := stat2.Size()
    
    // File should not have grown significantly if pages were reused
    growthRatio := float64(size2-size1) / float64(size1)
    assert.True(t, growthRatio < 0.1, "file should not grow much due to page reuse, growth: %.2f%%", growthRatio*100)
    
    // Verify all remaining keys exist
    for i := 400; i < 500; i++ {
        key := fmt.Sprintf("key%04d", i)
        expectedValue := fmt.Sprintf("value%04d", i)
        
        value, exists := db.Get([]byte(key))
        require.True(t, exists)
        assert.Equal(t, expectedValue, string(value))
    }
    
    // Verify all new keys exist
    for i := 0; i < 400; i++ {
        key := fmt.Sprintf("newkey%04d", i)
        expectedValue := fmt.Sprintf("newvalue%04d", i)
        
        value, exists := db.Get([]byte(key))
        require.True(t, exists)
        assert.Equal(t, expectedValue, string(value))
    }
}

func TestKVPersistenceWithFreeList(t *testing.T) {
    dbPath := filepath.Join(t.TempDir(), "persist_freelist.db")
    
    // Create database and perform operations
    db := &KV{Path: dbPath}
    err := db.Open()
    require.NoError(t, err)
    
    // Add and delete some keys
    for i := 0; i < 100; i++ {
        key := fmt.Sprintf("key%04d", i)
        value := fmt.Sprintf("value%04d", i)
        err = db.Set([]byte(key), []byte(value))
        require.NoError(t, err)
    }
    
    // Delete every other key
    for i := 0; i < 100; i += 2 {
        key := fmt.Sprintf("key%04d", i)
        deleted, err := db.Del([]byte(key))
        require.NoError(t, err)
        assert.True(t, deleted)
    }
    
    err = db.Close()
    require.NoError(t, err)
    
    // Reopen and verify state
    db2 := &KV{Path: dbPath}
    err = db2.Open()
    require.NoError(t, err)
    defer db2.Close()
    
    // Verify remaining keys
    for i := 1; i < 100; i += 2 {
        key := fmt.Sprintf("key%04d", i)
        expectedValue := fmt.Sprintf("value%04d", i)
        
        value, exists := db2.Get([]byte(key))
        require.True(t, exists)
        assert.Equal(t, expectedValue, string(value))
    }
    
    // Verify deleted keys don't exist
    for i := 0; i < 100; i += 2 {
        key := fmt.Sprintf("key%04d", i)
        _, exists := db2.Get([]byte(key))
        assert.False(t, exists)
    }
    
    // Add new keys that should reuse freed pages
    for i := 0; i < 50; i++ {
        key := fmt.Sprintf("newkey%04d", i)
        value := fmt.Sprintf("newvalue%04d", i)
        err = db2.Set([]byte(key), []byte(value))
        require.NoError(t, err)
    }
    
    // Verify new keys exist
    for i := 0; i < 50; i++ {
        key := fmt.Sprintf("newkey%04d", i)
        expectedValue := fmt.Sprintf("newvalue%04d", i)
        
        value, exists := db2.Get([]byte(key))
        require.True(t, exists)
        assert.Equal(t, expectedValue, string(value))
    }
}
