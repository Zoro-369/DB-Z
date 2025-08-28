package main

import (
    "fmt"
    "log"
    "os"
    "github.com/MoB-369/DB-Z/internal/storage"
    "github.com/MoB-369/DB-Z/internal/repl"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: database <db-file>")
        os.Exit(1)
    }
    
    dbPath := os.Args[1]
    
    // Initialize database
    db := &storage.KV{Path: dbPath}
    
    if err := db.Open(); err != nil {
        log.Fatalf("Failed to open database: %v", err)
    }
    defer db.Close()
    
    fmt.Printf("Database opened: %s\n", dbPath)
    
    // Start REPL
    r := repl.New(db)
    r.Start()
}
