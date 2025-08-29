# DB-Z

A lightweight, educational database implementation written in Go.

## 🎯 Project Overview

DB-Z is a complete database implementation that demonstrates the core principles behind modern databases. Built incrementally, it covers everything from basic file operations to advanced database concepts like B+trees, transactions, and crash recovery.

## ✨ Features

- **B+Tree Storage Engine**: Disk-based B+tree data structure for efficient key-value operations
- **ACID Compliance**: Atomicity and durability guarantees with crash recovery
- **Copy-on-Write**: Immutable data structures for safe concurrent operations  
- **Free List Management**: Efficient space reuse and garbage collection
- **Memory Mapping**: Uses mmap for efficient disk I/O operations
- **Interactive REPL**: Command-line interface for database operations

## 🏗️ Architecture

The database is built in layers, following a bottom-up approach:

1. **File Management**: Atomic file operations with fsync for durability
2. **B+Tree Engine**: Disk-based indexing data structure
3. **Key-Value Store**: High-level KV operations with crash recovery
4. **Space Management**: Free list for page recycling
5. **Interactive Shell**: REPL for user interaction

## 🚀 Getting Started

### Prerequisites

- Go 1.19 or higher
- Linux/Unix environment (uses syscalls)

### Building

```bash
# Clone the repository
git clone https://github.com/Zoro-369/DB-Z.git
cd DB-Z

# Build the project
make build

# Or build and run directly
make run-dev
```

### Usage

```bash
# Start the database with a file
./dbz mydb.db

# Or using make
make run ARGS="mydb.db"
```

### Interactive Commands

Once the REPL starts, you can use these commands:

```
> set key value    # Insert or update a key-value pair
> get key          # Retrieve value by key  
> del key          # Delete a key
> help             # Show available commands
> exit             # Exit the database
```

## 📁 Project Structure

```
.
├── cmd/database/          # Main application entry point
├── internal/
│   ├── btree/            # B+tree implementation
│   ├── repl/             # Interactive shell
│   ├── storage/          # Storage engine and KV operations
│   └── utility/          # Shared utilities
├── docs/                 # Documentation
└── Makefile            # Build automation
```

## 🔧 Development

### Available Make Targets

```bash
make build      # Build the application
make run        # Build and run (requires ARGS="dbfile.db")
make run-dev    # Quick run with mydb.db
make test       # Run all tests
make clean      # Clean build artifacts
```

### Testing

```bash
# Run all tests
make test

# Run specific package tests
go test ./internal/btree/
go test ./internal/storage/
```

## 📚 Learning Path

This project follows a structured learning approach:

1. **File Operations** - Atomic updates and crash safety
2. **Data Structures** - B+trees and disk-based operations  
3. **Storage Engine** - Copy-on-write and page management
4. **Space Management** - Free lists and garbage collection
5. **Crash Recovery** - Durability and consistency guarantees

## 🏛️ Database Principles Demonstrated

- **Atomicity**: All-or-nothing updates using copy-on-write
- **Durability**: fsync-based persistence with ordered writes  
- **Crash Recovery**: Consistent state recovery after failures
- **Space Efficiency**: Page-based allocation with free list management
- **Performance**: B+tree indexing for O(log N) operations

## 📖 Documentation

Detailed documentation is available in the `docs/` directory:

- [Architecture Overview](docs/ARCHITECTURE.md)
- [API Documentation](docs/API.md) 
- [Development Guide](docs/DEVELOPMENT.md)
- [Contributing Guidelines](docs/CONTRIBUTING.md)

## 🤝 Contributing

Contributions are welcome! Please read the [contributing guidelines](docs/CONTRIBUTING.md) first.

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable  
5. Submit a pull request

## 📝 License

This project is built for educational purposes. See LICENSE file for details.

## 📞 Contact

- GitHub: [@MoB-369](https://github.com/MoB-369)
- Repository: [DB-Z](https://github.com/MoB-369/DB-Z)

---

*"What I cannot create, I do not understand."* - Richard Feynman
