# go-tcp-chat

A real-time multi-room TCP chat server written in Go from scratch.
Connect using any TCP client — no browser needed.
```bash
telnet  8080
# or
nc  8080
```

---

## Features

- Multi-room chat — `/join roomname` to switch rooms
- Private messaging — `/msg username hello` to DM anyone
- Message history — last 20 messages shown when joining a room
- Persistent history — powered by Redis, survives server restarts
- Multi-instance ready — Redis pub/sub syncs messages across instances
- Concurrent — goroutine per client, mutex-protected shared state
- Dockerized — run the whole stack with one command

---

## Architecture
```
Clients (telnet/nc)
       │
       │  raw TCP (net.Conn)
       ▼
┌─────────────────────────┐
│     Go TCP Server        │
│                          │
│  net.Listener :8080      │
│  handleClient goroutine  │  ──► Redis Lists (history:room)
│  broadcaster goroutine   │  ──► Redis Pub/Sub (room:channel)
│  clients map + Mutex     │
└─────────────────────────┘
       │
       ▼
┌─────────────┐
│ Redis Stack  │
│ port 6379    │
│ RedisInsight │
│ port 8001    │
└─────────────┘
```

---

## Commands

| Command | Description |
|---|---|
| `/join roomname` | Join or create a room |
| `/msg username message` | Send a private message |

---

## Go Concepts Demonstrated

- **Goroutines** — one per connected client, launched with `go handleClient(conn)`
- **Channels** — `broadcast chan message` passes messages between goroutines
- **Mutexes** — `sync.Mutex` protects the shared `clients` map
- **Generics** — `Queue[T any]` ring buffer works for any type
- **Interfaces** — `net.Conn` abstracted for clean connection handling
- **Defer** — guaranteed cleanup on client disconnect

---

## Tech Stack

- **Go** — `net` package for raw TCP, no frameworks
- **Redis Stack** — Lists for history, Pub/Sub for multi-instance
- **Docker + docker-compose** — containerized app + Redis

---

## Run Locally

**Prerequisites:** Go 1.21+, Docker
```bash
# Clone
git clone https://github.com/AryaMajumder38/go-tcp-chat
cd go-tcp-chat

# Start everything
docker-compose up --build

# Connect (open multiple terminals)
nc localhost 8080
```

**Without Docker:**
```bash
# Start Redis
docker run -d --name redis-stack -p 6379:6379 redis/redis-stack:latest

# Run the app
go run .
```

---

## Project Structure
```
go-tcp-chat/
├── main.go          # Server entry point, broadcaster goroutine
├── queue.go         # Generic ring buffer Queue[T any]
├── redis.go         # Redis history and pub/sub
├── queue_test.go    # Unit tests for Queue[T]
├── Dockerfile       # Container build
├── docker-compose.yml
└── go.mod
```

---

## Tests
```bash
go test ./... -v
```

Covers: enqueue, ring buffer overflow, empty queue, generic type support.

---


