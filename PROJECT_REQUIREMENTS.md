# OrderFlow — Project Requirements

**Product:** OrderFlow  
**Tagline:** Business operations, simplified.  
**Status:** Initial product specification  
**Version:** 1.0

## 1. Product vision

OrderFlow is a multi-tenant SaaS platform that helps small and medium-sized businesses manage products, inventory, customers, orders, staff and business performance from one workspace.

The initial target market is Uganda, with an architecture that can support additional countries and currencies.

## 2. Problem statement

Many small businesses coordinate sales through messaging apps, phone calls, spreadsheets and handwritten records. This makes it difficult to maintain accurate stock, follow orders, understand sales performance and coordinate staff.

OrderFlow centralizes these operations while keeping each business's data isolated from other businesses.

## 3. Goals

- Provide a dependable order and inventory workflow.
- Allow one user to belong to multiple businesses.
- Enforce tenant isolation and role-based permissions on the server.
- Make routine business operations straightforward on desktop and mobile.
- Demonstrate sound Go engineering: concurrency, transactions, background work, testing and observability.
- Create a foundation for a commercially viable SaaS product.

## 4. Non-goals for the first release

The initial release will not attempt to provide:
- Full accounting or tax filing.
- Payroll or human-resources management.
- Complex procurement and supplier management.
- Multi-warehouse transfers.
- Native mobile applications.
- Automated AI forecasting.
- Built-in payment processing for every market.
- Microservices.

These may be considered after the core product is validated.

## 5. Users and roles

### Platform-level roles
- **Platform administrator:** Supports and administers the SaaS platform. Platform privileges must be separate from tenant roles.
- **User:** A person with an account who may belong to one or more businesses.

### Tenant-level roles
- **Owner:** Full control of a business, including settings and membership.
- **Admin:** Manages most business operations and staff, but cannot transfer ownership or perform owner-only actions.
- **Manager:** Manages day-to-day products, inventory, customers and orders.
- **Staff:** Performs explicitly granted operational tasks.

Authorization must be enforced by the Go API. Hiding a button in the frontend is not authorization.

## 6. Functional requirements

### 6.1 Authentication and account management
- Users can register, sign in and sign out.
- Passwords are stored using a modern password-hashing algorithm such as Argon2id.
- Sessions are server-managed and revocable.
- Users can retrieve their current profile.
- Password reset and email verification should be added before public launch.
- Session cookies must use appropriate Secure, HttpOnly and SameSite attributes in production.
- Cookie-authenticated state-changing requests must have CSRF protection.

### 6.2 Business and tenant management
- An authenticated user can create a business.
- The creator becomes its owner.
- A user can list businesses they belong to.
- A user can switch the active business.
- Business slugs are unique.
- Business settings include name, currency and timezone.
- Membership and invitation operations are scoped to a tenant.
- A user cannot access a tenant merely by guessing its ID or slug.

### 6.3 Team management
- Owners and authorized admins can invite team members.
- Invitations expire and are single-use.
- Invitation tokens are stored hashed.
- Authorized users can change member roles or revoke membership.
- The system prevents accidental removal of the final owner.

### 6.4 Product catalog
- Authorized members can create, view, update and archive products.
- Products can belong to categories.
- Products have tenant-scoped SKUs.
- Product records support name, description, selling price, cost price and status.
- Product variants may represent attributes such as size or colour.
- Product images are stored in object storage; the database stores metadata and object keys.
- Product listing supports search, filtering, sorting and pagination.

### 6.5 Inventory
- Each tracked product has an inventory record.
- Authorized users can record stock adjustments with a reason.
- Every stock change creates an immutable stock-movement record.
- The system supports low-stock thresholds.
- Reserved stock is distinguished from available stock.
- Inventory changes are transactional.
- Negative stock is prohibited by default; any backorder policy must be explicit.

### 6.6 Customers
- Authorized members can create and manage customer records.
- Customer information is tenant-scoped.
- Customer details include name and optional email, phone and address.
- Authorized users can view a customer's order history.

### 6.7 Orders
- Authorized members can create orders for a customer or walk-in sale.
- An order can contain multiple items.
- The server calculates totals; client-supplied totals are never trusted.
- Order items preserve product name, SKU and unit-price snapshots.
- Order creation, inventory reservation/deduction, stock movements and outbox event creation occur in a database transaction.
- Order submission supports idempotency keys.
- Order status transitions are validated by domain rules.
- Orders can be searched, filtered and paginated.
- Cancellation follows a defined stock-restoration policy and is audited.

### 6.8 Notifications and background processing
- The system can enqueue notifications after committed business events.
- Background work uses a durable outbox rather than relying only on in-memory channels.
- Failed jobs are retried with bounded backoff.
- Processing is idempotent where possible.
- Notification delivery status is recorded.

### 6.9 Dashboard and reporting
- Dashboard metrics are tenant-scoped.
- Users can view order counts, sales totals, low-stock counts and recent orders.
- Sales reports support date ranges and currency-aware aggregation.
- CSV export is available to authorized users.
- Metrics must define whether they represent gross sales, discounts, refunds or net sales.

### 6.10 Public storefront and tracking (post-MVP)
- A business can publish a public catalog.
- Customers can browse active products.
- Checkout creates an order through a safe public workflow.
- Customers can track an order using an unguessable tracking token.
- Public endpoints expose only deliberately public information.

## 7. Core business rules

1. Every tenant-owned record belongs to exactly one tenant.
2. The backend derives tenant access from authenticated membership, not an untrusted request field.
3. Tenant-owned relationships must not cross tenant boundaries.
4. Monetary values use integer minor units or an explicitly defined decimal representation; never binary floating point.
5. Every monetary amount is associated with an ISO currency code.
6. Order totals are calculated by the backend.
7. Historical order item prices and names are snapshots.
8. Stock changes must be recorded in stock movements.
9. Order and inventory operations use database transactions and appropriate row locking or atomic updates.
10. An idempotency key prevents duplicate processing of retried order requests.
11. Important changes create audit records.
12. Timestamps are stored in UTC; business timezone is used for display and business reporting boundaries.
13. Soft deletion or archiving is preferred for business records that must remain referenced by historical orders.

## 8. Quality attributes

### Security
- Tenant isolation is a release-blocking requirement.
- Validate all input at the API boundary.
- Use parameterized SQL.
- Apply rate limits to authentication and sensitive public endpoints.
- Avoid logging passwords, session tokens, invitation tokens or payment secrets.
- Use TLS in production.
- Apply least-privilege database credentials.
- Consider PostgreSQL Row-Level Security as defence in depth.

### Reliability
- Transactions protect critical multi-table operations.
- Outbox events survive process restarts.
- Workers tolerate retries and duplicate delivery.
- Graceful shutdown respects a deadline.
- Database migrations are repeatable and versioned.

### Performance
- Paginate potentially large lists.
- Add indexes based on query patterns.
- Avoid N+1 queries.
- Set request and database timeouts.
- Measure before adding caching.

### Maintainability
- Keep a modular monolith with clear module boundaries.
- Separate handlers, application services and persistence.
- Document API contracts with OpenAPI.
- Test domain rules and tenant boundaries.
- Use structured logs and consistent error responses.

### Accessibility and usability
- Responsive layouts.
- Keyboard-accessible controls.
- Clear empty, loading and error states.
- Forms provide actionable validation feedback.

## 9. MVP acceptance criteria

The MVP is ready for a controlled pilot when:

- A user can register, sign in and create a business.
- A user can belong to multiple businesses and switch between them.
- Tenant roles are enforced by the API.
- Products and categories can be managed.
- Inventory adjustments are recorded in a movement ledger.
- Customers can be managed.
- Orders can be created and transitioned through valid states.
- Concurrent orders cannot oversell stock.
- Duplicate submissions do not create duplicate orders.
- Dashboard data is tenant-scoped.
- Critical tenant-isolation tests pass.
- The app is deployable with documented backup and recovery procedures.

## 10. Success measures

Track these during pilot validation:
- Number of businesses onboarded.
- Weekly active businesses.
- Orders recorded per business.
- Percentage of orders with complete customer/order data.
- Inventory adjustment frequency.
- Time taken to complete common tasks.
- Error rate and API availability.
- Support requests and reasons for churn.

Do not assume willingness to pay from feature interest alone; interview target businesses and test pricing with real usage.
