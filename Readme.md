# BaaS - Backend-as-a-Service System

A multi-tenant Backend-as-a-Service (BaaS) platform built with Go that provides isolated NoSQL databases for each user/client. Each client gets their own dedicated database instance while being managed through a central admin database.

**Status:** 🚧 In Progress - Core infrastructure in place, API endpoints and advanced features pending.

---

## 🎯 Project Overview

This project implements a BaaS system that:

- **Multi-Tenant Architecture**: Each client/user receives their own isolated NoSQL database instance
- **Central Admin Database**: SQLite-based admin database to manage clients and their configurations
- **Client Management**: Track client information including business details, subscription plans, and domain configuration
- **Database Isolation**: Ensures complete data separation between tenants for security and performance

### Key Concepts

- **Admin Database** (`sql/admin/admin.db`): Central SQLite database containing client metadata, subscription info, and system tables
- **Client Databases** (`sql/clients/`): Individual database instances per client for their application data
- **Redis Integration**: Connection pooling and management for client database instances

---

## 📁 Project Structure

```
baas/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── go.sum
├── Readme.md              # This file
│
├── db/                    # Database layer
│   ├── init.go           # Initialize admin database & schema
│   ├── admindb.go        # Admin database operations
│   └── clientdb.go       # Client database operations
│
├── redis/                # Cache & connection management
│   └── conn.go          # Redis connection pool & client DB connections
│
├── sql/                 # Database files
│   ├── admin/           # Admin database storage
│   │   └── admin.db
│   └── clients/         # Client database instances
│
├── structs/            # Go data structures
│   └── structs.go      # Client struct & data models
│
├── global/             # Global state management
│
├── control/            # (Future) API controllers & endpoints
│
└── utils/              # (Future) Utility functions
```

---

## 🛠️ Technical Stack

- **Language**: Go 1.24.0
- **Primary DB**: SQLite (Admin Database)
- **Client DB**: NoSQL (planned/configured per client)
- **Web Framework**: Fiber v2 (dependency included, not yet integrated)
- **Connection Pooling**: Redis client management

### Key Dependencies

- `github.com/gofiber/fiber/v2` - HTTP web framework
- `github.com/mattn/go-sqlite3` - SQLite driver
- `github.com/google/uuid` - UUID generation for clients
- Standard Go SQL package for database operations

---

## 📊 Database Schema

### Admin Database (`admin.db`)

#### `client` Table
Stores client/user metadata and configuration:

```sql
CREATE TABLE client (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    business TEXT NOT NULL,
    address TEXT NOT NULL,
    plan INTEGER NOT NULL,
    start INTEGER NOT NULL,
    end INTEGER NOT NULL,
    pages INTEGER NOT NULL,
    db TEXT,
    phone TEXT NOT NULL,
    domain TEXT NOT NULL
);
```

**Fields:**
- `id`: Unique client identifier
- `name`: Client name
- `business`: Business name/type
- `address`: Physical address
- `plan`: Subscription plan ID
- `start`: Plan start timestamp
- `end`: Plan end timestamp
- `pages`: Page/resource allocation
- `db`: Reference to client's database location
- `phone`: Contact phone number
- `domain`: Client's domain

#### `tabs` Table
Tracks data structure definitions per client:

```sql
CREATE TABLE tabs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    structure TEXT NOT NULL,
    client INTEGER NOT NULL
);
```

---

## 🚀 Getting Started

### Prerequisites

- Go 1.24.0 or higher
- SQLite3

### Installation

1. Clone or navigate to the project directory:
   ```bash
   cd baas
   ```

2. Download dependencies:
   ```bash
   go mod tidy
   ```

### Running the Application

Currently, the application initializes the admin database and loads client connections:

```bash
go run main.go
```

**Current Behavior:**
1. Initializes admin SQLite database at `./sql/admin/admin.db`
2. Creates `client` and `tabs` tables if they don't exist
3. Opens connections to existing client databases via Redis connection pool
4. Remains running (awaiting API server integration)

---

## 📝 Core Components

### Database Initialization (`db/init.go`)
- Establishes connection to admin SQLite database
- Creates schema for `client` and `tabs` tables
- Uses WAL (Write-Ahead Logging) for performance
- Stores global database reference in `global.MyDb`

### Connection Management (`redis/conn.go`)
- Queries admin database for all registered clients
- Initializes database connection for each client
- Maintains connection pool in `global.Conn` map
- Enables per-client database isolation

### Data Models (`structs/structs.go`)
- `Client`: Represents a registered client with full metadata
- Includes JSON and database tags for serialization/ORM support

---

## 🔄 Multi-Tenant Flow

```
┌─────────────────────────────────────────────┐
│         Admin SQLite Database                │
│  (Central client registry & configuration)   │
└──────────┬──────────────────────────────────┘
           │
           ├─→ Client 1 Database (Isolated NoSQL)
           │
           ├─→ Client 2 Database (Isolated NoSQL)
           │
           └─→ Client N Database (Isolated NoSQL)

Application Layer:
- Single entry point manages all tenants
- Redis/connection pool isolates and routes requests
- Each client's data never crosses tenant boundaries
```

---

## ⏳ Current Status & Roadmap

### Implemented ✅
- [x] Admin database schema & initialization
- [x] Client metadata management structure
- [x] Database connection pooling framework
- [x] Go module structure & dependencies

### In Progress 🚧
- [ ] REST API endpoints (controllers in `control/`)
- [ ] Client CRUD operations
- [ ] Per-client database routing
- [ ] Authentication & authorization
- [ ] Plan/subscription management

### Planned 📋
- [ ] Dynamic schema creation per client
- [ ] Data backup & recovery
- [ ] Monitoring & logging
- [ ] Performance optimization
- [ ] Deployment configuration

---

## 📚 Usage Examples

### Initialize System

```go
package main

import (
    "baas/db"
    "baas/redis"
)

func main() {
    db.Init()           // Setup admin database
    redis.OpenConn()    // Load client connections
    defer global.MyDb.Close()
    
    // API server would start here
    // app.Listen(":8080")
}
```

### Access Client Database

```go
// Retrieve connection for specific client
clientConn := global.Conn[clientID]

// Execute queries against isolated client DB
rows, err := clientConn.Query("SELECT * FROM user_data")
```

---

## 🔒 Security Considerations

- **Tenant Isolation**: Each client's database is completely isolated
- **No Cross-Tenant Data**: Connection pooling ensures requests are routed to correct tenant DB
- **Planned**: API authentication and authorization layer

---

## 🤝 Contributing

This is an active development project. Future contributions should:
1. Follow Go code conventions
2. Implement features in appropriate modules
3. Add integration with HTTP handlers in `control/`
4. Maintain tenant isolation principles

---

## 📄 License

[Add your license here]

---

## 📞 Contact

For questions or issues about this BaaS system, please reach out to the development team.

---

**Last Updated**: December 30, 2025  
**Go Version**: 1.24.0
