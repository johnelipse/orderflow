# OrderFlow — System Architecture

**Version:** 1.0  
**Architecture style:** Modular monolith  
**Backend:** Go, Chi, net/http  
**Frontend:** Next.js, TypeScript  
**Database:** PostgreSQL

## 1. Architecture decisions

### Modular monolith first
OrderFlow will run as one backend application with distinct business modules. The API and worker processes may be separate deployments built from the same Go codebase.

This keeps deployment and transactions straightforward while preserving boundaries that can be extracted later if evidence justifies it.

### PostgreSQL as source of truth
PostgreSQL owns durable business data, transactional state and the outbox. Redis is an optional supporting service for cache, rate limiting, distributed pub/sub and ephemeral coordination. Redis must not be the only store for critical order or notification jobs.

### SQL-first persistence
Use `pgx` for PostgreSQL connectivity and `sqlc` to generate typed query code from SQL. Use versioned SQL migrations. Avoid introducing a second ORM abstraction unless a concrete requirement justifies it.

## 2. Logical architecture

```mermaid
flowchart TB
    Browser[Browser]
    Next[Next.js Web App]
    API[Go API - Chi]
    Auth[Authentication]
    Tenant[Tenant Context and RBAC]
    Products[Products and Categories]
    Inventory[Inventory]
    Orders[Orders]
    Customers[Customers]
    Reports[Reporting]
    Outbox[Transactional Outbox]
    Worker[Go Worker Process]
    PG[(PostgreSQL)]
    Redis[(Redis)]
    Storage[Object Storage]
    Mail[Email Provider]

    Browser --> Next
    Next --> API
    API --> Auth
    Auth --> Tenant
    Tenant --> Products
    Tenant --> Inventory
    Tenant --> Orders
    Tenant --> Customers
    Tenant --> Reports
    Products --> PG
    Inventory --> PG
    Orders --> PG
    Customers --> PG
    Reports --> PG
    Orders --> Outbox
    Inventory --> Outbox
    Outbox --> PG
    Worker --> PG
    Worker --> Redis
    Worker --> Mail
    API --> Storage
```

## 3. Request lifecycle

1. The browser sends a request to Next.js or directly to the Go API through the configured API origin.
2. The Go server applies request ID, logging, recovery, CORS and rate-limit middleware as appropriate.
3. Authentication middleware validates the server-managed session.
4. Tenant resolution verifies that the authenticated user is an active member of the selected tenant.
5. Authorization checks the required permission.
6. The handler parses and validates the request DTO.
7. The application service executes domain rules.
8. The repository executes parameterized SQL, using a transaction when required.
9. The handler returns a consistent JSON response and appropriate HTTP status.

Tenant IDs in URL paths or headers are selectors, not proof of authorization. The server must verify membership on every request.

## 4. Go package structure

```text
backend/
├── cmd/
│   ├── api/main.go
│   └── worker/main.go
├── internal/
│   ├── app/
│   │   ├── api.go
│   │   └── worker.go
│   ├── config/
│   ├── platform/
│   │   ├── database/
│   │   ├── cache/
│   │   ├── logger/
│   │   └── mail/
│   ├── middleware/
│   ├── auth/
│   ├── tenants/
│   ├── members/
│   ├── products/
│   ├── inventory/
│   ├── customers/
│   ├── orders/
│   ├── notifications/
│   ├── reports/
│   ├── audit/
│   └── outbox/
├── db/
│   ├── migrations/
│   └── queries/
├── api/openapi.yaml
├── tests/
├── Dockerfile
├── compose.yaml
├── sqlc.yaml
├── go.mod
└── Makefile
```

Each module should own its domain types, service logic and persistence interface/queries. Avoid circular imports and giant shared utility packages.

A practical module can contain:
- `handler.go`: HTTP transport.
- `service.go`: use cases and business rules.
- `repository.go`: persistence contract or adapter.
- `model.go`: domain types.
- `dto.go`: transport request/response types.
- `errors.go`: module-specific domain errors.
- `*_test.go`: tests.

Do not create interfaces automatically for every struct. Introduce interfaces at useful boundaries, especially where they enable testing or decouple a consumer from an implementation.

## 5. Frontend architecture

```text
web/
├── app/
│   ├── (marketing)/
│   ├── (auth)/
│   ├── (dashboard)/
│   │   └── [tenantSlug]/
│   │       ├── dashboard/
│   │       ├── orders/
│   │       ├── products/
│   │       ├── inventory/
│   │       ├── customers/
│   │       ├── team/
│   │       ├── analytics/
│   │       └── settings/
│   ├── store/[storeSlug]/
│   └── track/[trackingCode]/
├── components/
├── features/
├── hooks/
├── lib/
├── types/
└── public/
```

Use:
- Next.js App Router and TypeScript.
- Tailwind CSS and shadcn/ui.
- TanStack Query for server state where it adds value.
- Zod or equivalent validation for frontend form feedback; backend validation remains authoritative.
- A typed API client generated from or aligned with OpenAPI.
- Server components for suitable read-only/initial page rendering.
- Client components for interactive workflows.

Keep API origin and credentials configuration centralized. Do not expose secrets through `NEXT_PUBLIC_` variables.

## 6. Authentication and session security

Recommended initial approach:
- Password hashing with Argon2id.
- Opaque, cryptographically random session tokens.
- Store only a hash of the session token in PostgreSQL.
- Send the raw token in a Secure, HttpOnly, SameSite cookie.
- Rotate or revoke sessions on sensitive events.
- Apply CSRF protection to cookie-authenticated state-changing requests.
- Use TLS and strict cookie settings in production.

If Next.js and Go are on different origins, configure credentialed CORS for an explicit allowlist and choose cookie domain/SameSite settings carefully. A same-site deployment or reverse-proxy arrangement can simplify cookie security.

## 7. Multi-tenancy

Use shared-schema, shared-database tenancy initially. Every tenant-owned table includes `tenant_id`.

Required safeguards:
- Resolve tenant membership from the authenticated user.
- Scope every repository query by tenant ID.
- Include tenant ID in tenant-owned unique constraints.
- Use composite foreign keys where useful to prevent cross-tenant relationships.
- Add tenant-isolation integration tests for every module.
- Consider PostgreSQL RLS as defence in depth.

If using RLS with connection pooling, set tenant context transaction-locally (for example, with `SET LOCAL`) and ensure it cannot leak between pooled connections. The application must still enforce authorization.

## 8. Transactions and order consistency

Order creation is a critical transaction:
1. Validate tenant, permissions and request idempotency.
2. Begin transaction.
3. Lock or atomically update the relevant inventory rows.
4. Verify available quantity.
5. Create order and immutable item snapshots.
6. Reserve or deduct stock according to the chosen fulfillment policy.
7. Insert stock movement records.
8. Insert outbox event.
9. Commit.
10. Return the committed order.

Use a consistent lock order for multi-product orders to reduce deadlocks. Retry only recognized transient transaction failures, with bounded retries.

## 9. Background processing

Use a PostgreSQL transactional outbox:
- Business transaction writes an outbox row.
- Worker claims eligible rows safely, for example with `FOR UPDATE SKIP LOCKED`.
- Worker performs the side effect.
- Worker records success or schedules a retry.
- Failed events use bounded exponential backoff and eventually enter a dead-letter state for inspection.

Goroutines and channels are useful inside a worker process for controlled concurrency. They are not durable queues. Jobs must be recoverable from PostgreSQL after a crash.

Design handlers to tolerate duplicate delivery. Exactly-once external side effects generally cannot be guaranteed; use idempotency and deduplication.

## 10. Real-time events

Add WebSockets after the core REST workflows work.

- Authenticate the connection.
- Authorize tenant membership and event subscriptions.
- Publish events only to authorized tenant rooms.
- Use Redis Pub/Sub if multiple API instances need to share events.
- Treat WebSocket messages as notifications, not the source of truth. Clients should refetch authoritative data when needed.
- Apply message size limits, heartbeat/ping-pong and connection limits.

## 11. Observability

Initial:
- Structured logs using `log/slog`.
- Request IDs and correlation IDs.
- HTTP request duration/status metrics.
- Worker success/failure/retry metrics.
- Database pool metrics.
- Health endpoints separating liveness from readiness.

Later:
- OpenTelemetry traces.
- Prometheus metrics and Grafana dashboards.
- Error tracking.

Never log credentials, session tokens, invitation secrets or sensitive customer data unnecessarily.

## 12. Deployment topology

- Next.js: Vercel or a container platform.
- Go API: Docker container.
- Go worker: separate process/container from the same repository.
- PostgreSQL: managed database or carefully operated VPS database.
- Redis: managed or containerized supporting service.
- Object storage: S3-compatible provider.
- Email: transactional email provider.

Use automated migrations as a controlled deployment step. Back up PostgreSQL and test restoration, not just backup creation.

## 13. Architecture evolution

Build in this order:
1. HTTP API and PostgreSQL.
2. Authentication and tenant isolation.
3. Product, inventory and order modules.
4. Outbox worker.
5. Redis where required.
6. WebSockets.
7. Reporting and storefront.
8. Billing and advanced operations.

Do not split into microservices until scaling, team ownership or deployment requirements demonstrate a real need.
