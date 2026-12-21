# OrderFlow — Development Roadmap

**Target planning window:** 12 weeks  
**Delivery approach:** Incremental modular monolith  
**Priority:** Secure, useful MVP before advanced expansion

The schedule is a guide. Do not move to a later milestone simply because the calendar says so; meet the acceptance criteria first.

## 1. Milestone overview

| Milestone | Target | Main outcome |
|---|---:|---|
| M0 | Week 1 | Repository and development environment |
| M1 | Week 2 | Authentication foundation |
| M2 | Week 3 | Multi-tenant workspace and permissions |
| M3 | Week 4 | Product catalog |
| M4 | Week 5 | Inventory |
| M5 | Week 6 | Order engine |
| M6 | Week 7 | Durable background processing |
| M7 | Week 8 | Real-time updates |
| M8 | Week 9 | Analytics and reports |
| M9 | Week 10 | Public storefront |
| M10 | Week 11 | Security and quality hardening |
| M11 | Week 12 | Deployment and controlled pilot |

## 2. Milestone details

### M0 — Foundation
Tasks:
- Create repository with `backend/` and `web/`.
- Initialize Go module and Next.js application.
- Add Docker Compose for local PostgreSQL.
- Add configuration loading and validation.
- Add Chi server and structured logging.
- Add liveness and readiness endpoints.
- Add migration and sqlc configuration.
- Add Makefile and README instructions.
- Set up formatting, linting and CI basics.

Acceptance criteria:
- A new developer can start the project using documented commands.
- Go API starts and responds to health checks.
- Next.js can reach the API in local development.
- PostgreSQL migrations run successfully.

### M1 — Authentication
Tasks:
- Create users and sessions migrations.
- Implement registration and login.
- Hash passwords with Argon2id.
- Generate opaque session tokens and store only hashes.
- Implement logout and session revocation.
- Add authentication middleware.
- Add CSRF and cookie configuration.
- Add login/register frontend screens.

Acceptance criteria:
- Users can register, log in and log out.
- Invalid credentials do not reveal which field was wrong.
- Sessions expire and can be revoked.
- Secrets are not returned in API responses or logs.

### M2 — Multi-tenancy and membership
Tasks:
- Create tenants and tenant_members tables.
- Implement tenant creation and listing.
- Add tenant selection in the UI.
- Implement invitations and role assignment.
- Add permission checks.
- Scope tenant repositories.
- Add cross-tenant integration tests.
- Evaluate RLS as defence in depth.

Acceptance criteria:
- A user can belong to two businesses.
- Switching businesses changes the active workspace.
- A member cannot access another tenant's data.
- Unauthorized role operations are rejected.

### M3 — Product catalog
Tasks:
- Categories and products migrations.
- Product create/read/update/archive.
- Tenant-scoped SKU uniqueness.
- Product search, filtering and pagination.
- Product image upload flow using object storage.
- Product and category UI.

Acceptance criteria:
- Authorized members can manage products.
- Duplicate SKU within a tenant is rejected.
- Identical SKUs in separate tenants are allowed.
- Archived products do not appear in normal active catalog results.

### M4 — Inventory
Tasks:
- Inventory and stock movement tables.
- Initial stock creation.
- Stock adjustment service.
- Low-stock query.
- Transactional inventory updates.
- Inventory UI and movement history.
- Concurrency tests.

Acceptance criteria:
- Every adjustment creates a stock movement.
- Invalid negative stock is rejected.
- Tenant boundaries are enforced.
- Concurrent updates do not corrupt quantities.

### M5 — Orders
Tasks:
- Customers and orders migrations.
- Order and item DTOs.
- Server-side pricing calculation.
- Product snapshots.
- Order creation transaction.
- Stock reservation or deduction policy.
- Order status state machine.
- Cancellation and stock restoration.
- Idempotency-key handling.
- Order list/detail UI.

Acceptance criteria:
- Orders can be created with multiple items.
- Prices and totals are calculated by the backend.
- Order, inventory and outbox writes are atomic.
- Concurrent orders cannot oversell.
- Duplicate requests do not create duplicate orders.
- Invalid status transitions are rejected.

### M6 — Background processing
Tasks:
- Outbox schema and repository.
- Worker process entry point.
- Safe event claiming.
- Bounded goroutine worker pool.
- Retry/backoff policy.
- Email provider adapter.
- Notification logs.
- Graceful shutdown and recovery tests.

Acceptance criteria:
- Events committed with business data survive API/worker restarts.
- Multiple workers do not claim the same event simultaneously.
- Failed work is retried and eventually marked dead when appropriate.
- Duplicate processing does not create unacceptable duplicate effects.

### M7 — Real-time updates
Tasks:
- WebSocket endpoint.
- Authentication and tenant authorization.
- Connection lifecycle and cleanup.
- Tenant event hub.
- Redis Pub/Sub for multiple instances.
- Frontend subscription and reconnect handling.

Acceptance criteria:
- Authorized team members receive order updates.
- Users cannot subscribe to another tenant's events.
- Disconnected clients can recover by refetching current state.
- Connection limits and timeouts are configured.

### M8 — Analytics
Tasks:
- Define sales and order metrics precisely.
- Add tenant-scoped aggregate queries.
- Dashboard cards and charts.
- Date-range filters.
- CSV export.
- Query performance review.

Acceptance criteria:
- All analytics are tenant-scoped.
- Time boundaries respect tenant timezone.
- Currency is explicit.
- Metrics reconcile with underlying order records.

### M9 — Storefront
Tasks:
- Storefront publication settings.
- Public product catalog.
- Cart and checkout UI.
- Safe public order creation.
- Public tracking token.
- Abuse protection and rate limits.

Acceptance criteria:
- Only published products are visible.
- Public endpoints expose no private business/customer data.
- Checkout validates prices and stock on the server.
- Tracking tokens are unguessable and revocable where appropriate.

### M10 — Security and quality
Tasks:
- Review authentication, authorization and tenant isolation.
- Run race detector.
- Add integration and end-to-end tests.
- Review SQL indexes and query plans.
- Add request limits and rate limiting.
- Review CORS, CSRF, cookie and TLS configuration.
- Add structured logs and metrics.
- Test database backup restoration.

Acceptance criteria:
- Critical security tests pass.
- No known cross-tenant access path remains.
- Critical workflows have integration coverage.
- Operational runbooks exist.

### M11 — Deployment and pilot
Tasks:
- Build production Docker images.
- Configure CI/CD.
- Provision production database and Redis if required.
- Configure object storage and email.
- Run migrations as a controlled release step.
- Configure domain, TLS and environment secrets.
- Add backups and monitoring.
- Seed a demo tenant.
- Onboard a small group of pilot businesses.
- Collect feedback and prioritize fixes.

Acceptance criteria:
- Production deployment is repeatable.
- Health checks and logs are accessible.
- Restore procedure has been tested.
- Pilot users can complete core workflows.
- Known limitations are documented.

## 3. MVP launch gate

The first controlled release requires:
- Authentication and sessions.
- Tenant creation and switching.
- Tenant membership and permissions.
- Products and categories.
- Inventory adjustments and movement ledger.
- Customers.
- Order creation and status changes.
- Transactional stock consistency.
- Dashboard basics.
- Tenant-isolation and concurrency tests.
- Production deployment and backup plan.

Storefront, subscription billing, advanced analytics and multi-warehouse functionality can follow.

## 4. Definition of done for a feature

A feature is done only when:
- Requirements and permission rules are clear.
- Database migration exists and has been reviewed.
- Backend validation and domain rules are implemented.
- Tenant scoping is enforced.
- Unit and integration tests are added.
- API contract and error responses are documented.
- Frontend loading, empty, success and error states are handled.
- Logs are useful and contain no secrets.
- Documentation is updated.

## 5. Suggested Git workflow

- `main`: releasable branch.
- `feat/<module>-<description>`: feature branches.
- `fix/<description>`: bug fixes.
- Use small pull requests.
- Require tests and CI before merging.
- Use conventional commit messages if helpful.

Example:
```text
feat/auth-session-management
feat/tenant-membership
feat/products-crud
feat/inventory-adjustments
feat/orders-transaction
fix/order-idempotency
```

## 6. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Cross-tenant data exposure | Tenant-scoped repositories, composite constraints, RLS evaluation and adversarial tests |
| Overselling inventory | Transactions, row locks/atomic updates and concurrency tests |
| Lost background jobs | Transactional outbox and worker recovery |
| Duplicate orders | Idempotency keys and request hashes |
| Scope expansion | MVP launch gate and deferred feature list |
| Premature complexity | Modular monolith; add Redis/WebSockets only when needed |
| Poor product-market fit | Interview businesses and run a small pilot early |
| Operational data loss | Automated backups and tested restoration |

## 7. Post-MVP backlog

Prioritize based on pilot feedback:
- Subscription plans and billing.
- Multiple warehouses and stock transfers.
- Barcode scanning.
- WhatsApp notifications.
- Mobile-money payment integrations.
- Supplier and purchase-order management.
- Advanced permissions.
- Customer self-service accounts.
- Sales forecasting.
- Audit log viewer.
