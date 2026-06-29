# CEX - Centralized Cryptocurrency Exchange in Go

> Building a production-oriented Centralized Exchange (CEX) from scratch in Go with a strong focus on system design, domain modeling, and high-performance backend engineering.

---

# 🚀 Project Goal

This project is not another CRUD application.

The goal is to understand and implement how a real cryptocurrency exchange works internally, starting from first principles.

Instead of copying an existing project, every component is being designed and implemented step by step with proper engineering practices.

Topics include:

- Event-Driven Architecture
- Domain-Driven Design (DDD)
- Matching Engine
- Order Book
- Trade Execution
- Ledger & Balance Management
- Kafka Event Streaming
- PostgreSQL Read Models
- WebSocket Market Data
- Recovery & Replay
- Clean Architecture
- Production-grade Go

---

# 🏗 High Level Architecture

```text
                    Clients
                        │
                        ▼
              HTTP / WebSocket Gateway
                        │
                        ▼
               Application Layer
                        │
                        ▼
               Command Publisher
                        │
                        ▼
                  Kafka (Later)
                        │
                        ▼
                 Matching Engine
                        │
                        ▼
                  Event Stream
                        │
        ┌───────────────┼───────────────┐
        ▼               ▼               ▼
   PostgreSQL      Market Feed      User Stream
```

---

# 📂 Current Project Structure

```
cmd/
    gateway/

internal/
│
├── application/
│   ├── command/
│   ├── service/
│   └── topics/
│
├── config/
│
├── domain/
│   └── order/
│
├── infrastructure/
│   └── messaging/
│
├── logger/
│
├── server/
│
└── transport/
    └── http/
        ├── handler/
        ├── request/
        ├── response/
        └── middleware/
```

---

# ✅ Features Completed

### Bootstrap

- Application configuration
- Structured logging using slog
- Dependency Injection
- HTTP Server
- Gin Router

### Domain

- Order Aggregate
- Strongly Typed Enums
- Order Validation
- Order State Machine
- Domain Errors

### Application Layer

- Commands
- Order Service
- Publisher Interface

### Infrastructure

- Mock Command Publisher

### Transport

- REST Endpoint
- Request DTO
- Response DTO
- Order Handler

---

# 🛣 Roadmap

## Phase 1

- [x] Project Setup
- [x] Logger
- [x] Configuration
- [x] Dependency Injection
- [x] HTTP Server
- [x] Order Domain
- [x] Commands
- [x] Application Service
- [x] Mock Publisher
- [x] First API

---

## Phase 2

- [ ] HTTP Middleware
- [ ] Request Mapper
- [ ] Standard Response Builder
- [ ] Authentication
- [ ] Request Tracing

---

## Phase 3

- [ ] Asset Domain
- [ ] Market Domain
- [ ] Balance Domain
- [ ] Double Entry Ledger

---

## Phase 4

- [ ] Order Book
- [ ] Price Levels
- [ ] FIFO Queues
- [ ] Matching Engine
- [ ] Trade Generation

---

## Phase 5

- [ ] Kafka Integration
- [ ] Event Store
- [ ] PostgreSQL Consumers
- [ ] WebSocket Feed
- [ ] Market Snapshots

---

## Phase 6

- [ ] Recovery
- [ ] Replay
- [ ] Performance Optimization
- [ ] Benchmarking

---

# 🧠 Engineering Principles

This project follows several core software engineering principles:

- Domain-Driven Design (DDD)
- Event-Driven Architecture
- CQRS
- Dependency Injection
- Interface-Based Design
- Single Responsibility Principle
- Rich Domain Model
- High Cohesion, Low Coupling

---

# ⚙️ Tech Stack

| Layer | Technology |
|---------|------------|
| Language | Go |
| HTTP | Gin |
| Logging | slog |
| Precision | shopspring/decimal |
| UUID | google/uuid |
| Event Streaming | Kafka (Planned) |
| Database | PostgreSQL (Planned) |
| Cache | Redis (Planned) |
| WebSocket | Gorilla/WebSocket (Planned) |

---

# 📚 Learning Objective

This repository is being built as a learning project with production-quality engineering practices.

The objective is to understand:

- Why exchanges are designed this way
- How event-driven systems work
- How to build deterministic matching engines
- How to model business domains correctly
- How to write maintainable backend systems in Go

Every major design decision is documented before implementation.

---

# ⭐ Current Status

🚧 Under Active Development

Current milestone:

**Gateway + Order Domain + Vertical Slice completed**

Next milestone:

**HTTP Middleware → Market Domain → Matching Engine**

---

## License

MIT