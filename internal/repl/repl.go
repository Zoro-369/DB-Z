package repl

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    "github.com/MoB-369/DB-Z/internal/storage"
)

type REPL struct {
    db *storage.KV
}

func New(db *storage.KV) *REPL {
    return &REPL{db: db}
}

func (r *REPL) Start() {
    fmt.Println("Welcome to the database REPL!")
    fmt.Println("Type 'help' for commands or 'exit' to quit.")
    
    scanner := bufio.NewScanner(os.Stdin)
    
    for {
        fmt.Print("> ")
        if !scanner.Scan() {
            break
        }
        
        line := strings.TrimSpace(scanner.Text())
        if line == "" {
            continue
        }
        
        if line == "exit" {
            break
        }
        
        r.processCommand(line)
    }
}

func (r *REPL) processCommand(cmd string) {
    parts := strings.Fields(cmd)
    if len(parts) == 0 {
        return
    }
    
    switch strings.ToLower(parts[0]) {
    case "get":
        if len(parts) != 2 {
            fmt.Println("Usage: get <key>")
            return
        }
        r.handleGet(parts[1])
    case "set":
        if len(parts) != 3 {
            fmt.Println("Usage: set <key> <value>")
            return
        }
        r.handleSet(parts[1], parts[2])
    case "del":
        if len(parts) != 2 {
            fmt.Println("Usage: del <key>")
            return
        }
        r.handleDel(parts[1])
    case "help":
        r.printHelp()
    default:
        fmt.Printf("Unknown command: %s\n", parts[0])
    }
}

func (r *REPL) handleGet(key string) {
    value, exists := r.db.Get([]byte(key))
    if exists {
        fmt.Printf("%s\n", value)
    } else {
        fmt.Println("Key not found")
    }
}

func (r *REPL) handleSet(key, value string) {
    err := r.db.Set([]byte(key), []byte(value))
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Println("OK")
    }
}

func (r *REPL) handleDel(key string) {
    deleted, err := r.db.Del([]byte(key))
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else if deleted {
        fmt.Println("OK")
    } else {
        fmt.Println("Key not found")
    }
}

func (r *REPL) printHelp() {
    fmt.Println("Available commands:")
    fmt.Println("  get <key>        - Get value by key")
    fmt.Println("  set <key> <val>  - Set key-value pair")
    fmt.Println("  del <key>        - Delete key")
    fmt.Println("  help             - Show this help")
    fmt.Println("  exit             - Exit the REPL")
}
