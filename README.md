# systems-mastery

A long-term learning repo with three tracks, each going from the basics to advanced material:

| Track | Goal | Curriculum |
|---|---|---|
| 🦀 **Rust** | Write production-grade Rust: ownership, traits, async, unsafe, performance | [rust/ROADMAP.md](rust/ROADMAP.md) |
| 🐹 **Go** | Write idiomatic, concurrent, production Go services | [go/ROADMAP.md](go/ROADMAP.md) |
| 🌐 **Distributed Systems** | Learn the theory and practice in depth: models, consensus, replication, transactions, papers | [distributed-systems/ROADMAP.md](distributed-systems/ROADMAP.md) |

## Learning order

1. **Go**: fast-track the basics (diagnostic first, since Go is already familiar), then go deep on concurrency, services and internals.
2. **Rust**: the basics through ownership, traits and error handling.
3. **Distributed systems**: theory, models and papers.
4. **Build it**: come back and implement what we learned in distributed systems (clocks, Raft, replicated KV, sharding…) in Go and Rust, reaching the advanced Rust phases along the way.

## How this repo works

- Each track is split into numbered **phases** (`00-basics`, `01-...`), and each phase is split into **lessons**.
- Every lesson folder has:
  - `README.md`: concept notes written while learning
  - code: runnable examples and exercises
  - tests where they make sense: proof that you understand it
- Progress is tracked with the checkboxes in each `ROADMAP.md`.
- `notes/` holds cross-cutting notes, paper summaries and an "aha" log.

## Layout

```
systems-mastery/
├── rust/                  # Cargo workspace
│   ├── Cargo.toml
│   ├── ROADMAP.md
│   └── 00-basics/hello/
├── go/                    # Go module (go.work-ready)
│   ├── go.mod
│   ├── ROADMAP.md
│   └── 00-basics/hello/
├── distributed-systems/   # Theory, labs and projects (implemented in Go and Rust)
│   ├── ROADMAP.md
│   └── 00-foundations/
└── notes/
```

## Quick start

```bash
cd rust && cargo run -p hello
cd go && go run ./00-basics/hello
```
