# OrderFlow — Go Learning Roadmap

**Goal:** Learn advanced, practical Go by building a production-minded SaaS backend.

This roadmap is project-driven. Study a concept, implement it in OrderFlow, write tests, and explain the trade-offs in your own words.

## 1. Learning principles

- Prefer the Go standard library where it is appropriate.
- Read package documentation and small examples before adopting libraries.
- Write tests alongside features.
- Use interfaces where they solve a real dependency or testing problem.
- Do not equate goroutine usage with good concurrency; first identify the concurrency problem.
- Use the database for cross-process correctness.
- Keep a short engineering journal explaining decisions and bugs.

## 2. Phase-by-phase roadmap

### Phase 1 — Go foundations and HTTP
**Project work:** Health endpoint and server bootstrap.

Learn:
- Go modules and package organization.
- Structs, methods, pointers and interfaces.
- Errors and error wrapping.
- JSON encoding/decoding.
- `net/http`, handlers and middleware.
- Context basics.
- Configuration and environment variables.
- Structured logging with `log/slog`.

Exercises:
1. Create a small HTTP server without a framework.
2. Add Chi routing and middleware.
3. Implement `/health/live`.
4. Validate a JSON request and return structured errors.
5. Write handler tests with `httptest`.

You should be able to explain request handling, middleware order and error propagation.

### Phase 2 — PostgreSQL and persistence
**Project work:** Users, tenants and products.

Learn:
- SQL joins, constraints and indexes.
- Transactions and isolation.
- `pgx` connection pools.
- Context-aware database calls.
- SQL migrations.
- sqlc query generation.
- Repository boundaries.

Exercises:
1. Connect to PostgreSQL.
2. Create and roll back migrations.
3. Generate typed queries with sqlc.
4. Implement a transaction that creates related records.
5. Test repositories against a real PostgreSQL database.

You should be able to explain why constraints belong in the database as well as the application.

### Phase 3 — Authentication and security
**Project work:** Registration, login, sessions and tenant membership.

Learn:
- Password hashing with Argon2id.
- Cryptographically secure random values.
- Opaque session design and token hashing.
- Cookies and CSRF.
- Authentication vs authorization.
- RBAC.
- Secure error handling and rate limiting.

Exercises:
1. Create and revoke sessions.
2. Add authentication middleware.
3. Implement tenant membership checks.
4. Write tests for unauthorized and cross-tenant access.
5. Review logs and responses for secret leakage.

You should be able to explain the session lifecycle and how tenant access is proven.

### Phase 4 — Domain logic and transactions
**Project work:** Products, inventory and orders.

Learn:
- Domain invariants.
- Service-layer design.
- Transaction boundaries.
- Row-level locking.
- Atomic SQL updates.
- Idempotency.
- Deadlocks and retryable transaction errors.

Exercises:
1. Create an order with multiple items in one transaction.
2. Prevent overselling under concurrent requests.
3. Record every stock change in a ledger.
4. Implement valid order-state transitions.
5. Simulate duplicate requests with idempotency keys.

You should be able to explain why a Go mutex cannot protect inventory across multiple API instances.

### Phase 5 — Concurrency in Go
**Project work:** Background workers and notifications.

Learn:
- Goroutines and channels.
- Buffered vs unbuffered channels.
- `select`.
- `sync.Mutex`, `sync.RWMutex` and `sync.WaitGroup`.
- Worker pools and backpressure.
- `context.Context` cancellation.
- Race conditions and `go test -race`.

Exercises:
1. Build a bounded worker pool.
2. Add cancellation and graceful worker shutdown.
3. Prevent goroutine leaks.
4. Measure throughput at different worker counts.
5. Use the race detector and fix any races.

Use goroutines for independent work, but keep durable jobs in the database outbox.

### Phase 6 — Reliable background processing
**Project work:** Transactional outbox.

Learn:
- At-least-once delivery.
- Idempotent consumers.
- Retry policies and exponential backoff.
- Dead-letter handling.
- PostgreSQL `FOR UPDATE SKIP LOCKED`.
- Worker leases and recovery after crashes.

Exercises:
1. Write an outbox row in the order transaction.
2. Claim events safely with multiple workers.
3. Simulate worker termination during processing.
4. Recover expired processing leases.
5. Record attempts and permanent failures.

You should be able to explain why exactly-once delivery to an external email provider is generally not guaranteed.

### Phase 7 — Real-time communication
**Project work:** Live order updates.

Learn:
- WebSocket lifecycle.
- Connection ownership and cleanup.
- Concurrent writes and synchronization.
- Heartbeats and timeouts.
- Tenant-scoped fan-out.
- Redis Pub/Sub for multiple instances.

Exercises:
1. Authenticate WebSocket connections.
2. Subscribe clients to authorized tenant events.
3. Broadcast order updates.
4. Handle disconnects and reconnects.
5. Run two API instances and test event propagation.

WebSocket events are hints to refresh authoritative data, not a replacement for the REST API or database.

### Phase 8 — Performance and operations
**Project work:** Production hardening.

Learn:
- Benchmarks and profiling.
- `pprof`.
- CPU and memory profiling.
- Database query plans.
- Connection-pool tuning.
- HTTP server timeouts.
- Graceful shutdown.
- Structured observability.
- OpenTelemetry concepts.

Exercises:
1. Benchmark a hot service function.
2. Inspect a slow SQL query with `EXPLAIN ANALYZE`.
3. Profile a representative load test.
4. Shut down while requests and jobs are active.
5. Verify readiness and liveness behavior.

## 3. Suggested weekly study rhythm

For each feature:
1. Read the relevant Go documentation.
2. Write a small isolated experiment.
3. Implement the feature in OrderFlow.
4. Add unit and integration tests.
5. Run formatting, static checks and race detection.
6. Write down what you learned and why you chose the implementation.

## 4. Commands to become comfortable with

```bash
go mod init example.com/orderflow
go mod tidy
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
go test -bench=. ./...
go test -run TestName ./...
go build ./...
```

Use `go tool pprof` with profiles generated by your application or benchmarks when profiling becomes relevant.

## 5. Suggested quality gates

Before merging a backend feature:
- Code is formatted.
- `go vet ./...` passes.
- Unit tests pass.
- Relevant integration tests pass.
- Tenant isolation is tested.
- Race detector passes for concurrency-sensitive code.
- Errors are wrapped and mapped consistently.
- Logs contain useful context but no secrets.
- API documentation is updated.

## 6. Go documentation

Use primary documentation as the source of truth:
- Go documentation: https://go.dev/doc/
- A Tour of Go: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- Go standard library: https://pkg.go.dev/std
- Go database/sql guide: https://go.dev/doc/database/
- Chi router: https://github.com/go-chi/chi
- pgx: https://github.com/jackc/pgx
- sqlc: https://docs.sqlc.dev/

## 7. Completion standard

You have learned a concept when you can:
- Explain the problem it solves.
- Implement it without blindly copying generated code.
- Test normal and failure paths.
- Identify its trade-offs.
- Debug a realistic failure involving it.
- Explain how it behaves when the application runs on more than one instance.
