# 🐹 Go Roadmap: from basics to advanced

## Phase 0: Basics (fast-track)
- [ ] Lesson 01: [Diagnostic](00-basics/01-diagnostic): find the gaps
- [ ] Lesson 02: [Slices, properly](00-basics/02-slices)
- [ ] Toolchain: `go` command, modules, `go vet`, `gofmt`, `gopls`
- [ ] Types, variables, constants, `iota`, zero values
- [ ] Control flow, functions, multiple returns, variadics, closures
- [ ] Arrays, slices (internals: len/cap/backing array), maps, strings and runes
- [ ] Structs, methods, pointer vs value receivers
- [ ] Packages, visibility, project layout

## Phase 1: Idiomatic Go
- [ ] Interfaces, implicit satisfaction, embedding, small interfaces
- [ ] Error handling: wrapping, `errors.Is/As`, sentinel vs typed errors
- [ ] `defer`, `panic`, `recover`
- [ ] Generics: type parameters and constraints
- [ ] Testing: table tests, subtests, benchmarks, fuzzing, `testify` (optional)

## Phase 2: Concurrency
- [ ] Goroutines and the scheduler (G-M-P model)
- [ ] Channels: buffered/unbuffered, `select`, closing semantics
- [ ] `sync`: Mutex, RWMutex, WaitGroup, Once, Pool, `atomic`
- [ ] `context`: cancellation, deadlines, propagation
- [ ] Patterns: pipelines, fan-in/fan-out, worker pools, errgroup, rate limiting
- [ ] Race detector and avoiding goroutine leaks

## Phase 3: Building services
- [ ] `net/http` deeply: handlers, middleware, servers, clients, timeouts
- [ ] JSON, encoding, validation
- [ ] Databases: `database/sql`, pgx, migrations, transactions
- [ ] gRPC and Protobuf
- [ ] Configuration, structured logging (`slog`), graceful shutdown

## Phase 4: Advanced
- [ ] Runtime internals: GC, escape analysis, memory model
- [ ] Profiling: pprof, trace, benchmarks and optimization
- [ ] `unsafe`, reflection, cgo (and when not to use them)
- [ ] Observability: metrics, tracing (OpenTelemetry)
- [ ] Code generation and tooling

## Capstone projects
- [ ] A distributed job queue
- [ ] A rate-limited API gateway with service discovery
- [ ] A Raft-backed replicated KV store (shared with the distributed-systems track)
