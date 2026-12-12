# 🦀 Rust Roadmap: from basics to advanced

## Phase 0: Basics
- [ ] Toolchain: rustup, cargo, clippy, rustfmt, rust-analyzer
- [ ] Variables, mutability, shadowing, scalar and compound types
- [ ] Functions, expressions vs statements, control flow
- [ ] Structs, enums, `match`, `if let`, `let else`
- [ ] Modules, crates, packages, visibility
- [ ] Collections: `Vec`, `String`/`&str`, `HashMap`
- [ ] Error handling: `Option`, `Result`, `?`, panics

## Phase 1: Ownership and the borrow checker
- [ ] Ownership, move semantics, `Copy` vs `Clone`
- [ ] References, borrowing rules, slices
- [ ] Lifetimes: elision, annotations, `'static`
- [ ] Interior mutability: `Cell`, `RefCell`
- [ ] Smart pointers: `Box`, `Rc`, `Arc`, `Weak`

## Phase 2: Abstractions
- [ ] Traits, trait objects (`dyn`), generics, monomorphization
- [ ] Associated types, operator overloading, blanket impls
- [ ] Iterators and closures (`Fn`, `FnMut`, `FnOnce`)
- [ ] Error design: `thiserror` / `anyhow`, custom error types
- [ ] Testing: unit, integration, doc tests, property tests (`proptest`)

## Phase 3: Concurrency
- [ ] Threads, `Send`/`Sync`, `Mutex`, `RwLock`, channels
- [ ] Atomics and memory ordering
- [ ] Rayon for data parallelism
- [ ] Build a thread pool from scratch

## Phase 4: Async Rust
- [ ] Futures, `Poll`, wakers: write a mini executor
- [ ] Tokio: tasks, `select!`, channels, timeouts, cancellation
- [ ] `Pin` and self-referential types
- [ ] Networking: TCP server, framing, `tower`, `axum`, `tonic` (gRPC)

## Phase 5: Advanced
- [ ] Declarative macros, then procedural macros
- [ ] `unsafe` Rust, raw pointers, FFI, Miri
- [ ] Variance, PhantomData, advanced lifetimes, HRTBs
- [ ] Performance: profiling, benchmarking (`criterion`), allocation control
- [ ] Zero-cost abstraction design and API guidelines

## Capstone projects
- [ ] Build your own Redis-compatible KV server (async, RESP protocol)
- [ ] An LSM-tree storage engine
- [ ] A Raft implementation (shared with the distributed-systems track)
