# 🌐 Distributed Systems: in depth

Theory first, then papers, then building it ourselves. Labs are implemented in Go and Rust.

## Phase 0: Foundations
- [ ] What makes a system distributed: the 8 fallacies of distributed computing
- [ ] System models: synchronous, asynchronous, partially synchronous
- [ ] Failure models: crash-stop, crash-recovery, omission, Byzantine
- [ ] Networking basics: TCP/UDP, RPC, serialization, timeouts, retries, idempotency

## Phase 1: Time, order and causality
- [ ] Physical clocks, NTP, clock skew
- [ ] Lamport clocks, vector clocks, hybrid logical clocks
- [ ] Happens-before, causal ordering
- [ ] Broadcast: best-effort, reliable, FIFO, causal, total order

## Phase 2: Replication and consistency
- [ ] Leader/follower, multi-leader, leaderless (Dynamo-style quorums)
- [ ] Consistency models: linearizability, sequential, causal, eventual
- [ ] CAP and PACELC, and why they are often misused
- [ ] CRDTs and conflict resolution
- [ ] Anti-entropy, Merkle trees, gossip protocols

## Phase 3: Consensus
- [ ] FLP impossibility
- [ ] Two-phase and three-phase commit
- [ ] Paxos (single-decree, then Multi-Paxos)
- [ ] Raft: leader election, log replication, snapshots, membership changes
- [ ] Byzantine fault tolerance: PBFT, overview of blockchain consensus

## Phase 4: Storage and transactions
- [ ] Storage engines: B-trees vs LSM-trees, WAL
- [ ] Partitioning/sharding, consistent hashing, rebalancing
- [ ] Isolation levels, MVCC, serializability, snapshot isolation
- [ ] Distributed transactions: 2PC, Percolator, Spanner (TrueTime), Calvin
- [ ] Deterministic databases

## Phase 5: Large-scale systems (paper reading)
- [ ] MapReduce, GFS, Bigtable
- [ ] Dynamo, Cassandra
- [ ] Chubby, ZooKeeper, etcd
- [ ] Spanner, CockroachDB, FoundationDB
- [ ] Kafka and log-based architectures

## Phase 6: Verification and operations
- [ ] Formal specification with TLA+
- [ ] Testing: Jepsen-style fault injection, deterministic simulation
- [ ] Observability, SLOs, failure handling in production

## Labs
- [ ] Lab 1: MapReduce
- [ ] Lab 2: Raft
- [ ] Lab 3: Fault-tolerant KV service on Raft
- [ ] Lab 4: Sharded KV service
- [ ] Fly.io Gossip Glomers challenges (Maelstrom)
