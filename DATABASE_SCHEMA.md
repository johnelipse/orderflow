# OrderFlow — Database Schema

**Database:** PostgreSQL  
**Schema strategy:** Shared database and shared schema, tenant-scoped rows  
**Migration tool:** golang-migrate  
**Query tooling:** sqlc + pgx

This document defines the logical schema and important constraints. Exact SQL migrations should be authored and reviewed incrementally.

## 1. Conventions

- Primary keys: UUID.
- Timestamps: `timestamptz`, stored in UTC.
- Tenant-owned tables: include `tenant_id`.
- Money: `bigint` minor units plus a currency code on the owning business/order. Do not use floating point.
- Quantities: choose a suitable `numeric` scale if fractional stock is required; otherwise use integer quantities. Decide this before implementation.
- Status values: constrained text or PostgreSQL enums. Prefer check constraints or carefully managed lookup values when statuses may evolve.
- Use `created_at` and `updated_at` consistently.
- Use `archived_at` or status for archival where historical references must remain valid.

## 2. Entity relationship overview

```mermaid
erDiagram
    USERS ||--o{ TENANT_MEMBERS : belongs
    TENANTS ||--o{ TENANT_MEMBERS : has
    TENANTS ||--o{ INVITATIONS : issues
    TENANTS ||--o{ CATEGORIES : owns
    TENANTS ||--o{ PRODUCTS : owns
    CATEGORIES ||--o{ PRODUCTS : classifies
    PRODUCTS ||--o{ PRODUCT_VARIANTS : has
    PRODUCTS ||--o{ INVENTORY : tracked
    TENANTS ||--o{ CUSTOMERS : owns
    TENANTS ||--o{ ORDERS : owns
    CUSTOMERS ||--o{ ORDERS : places
    ORDERS ||--|{ ORDER_ITEMS : contains
    PRODUCTS ||--o{ ORDER_ITEMS : snapshots
    ORDERS ||--o{ ORDER_STATUS_HISTORY : changes
    PRODUCTS ||--o{ STOCK_MOVEMENTS : records
    ORDERS ||--o{ STOCK_RESERVATIONS : reserves
    TENANTS ||--o{ AUDIT_LOGS : records
    TENANTS ||--o{ OUTBOX_EVENTS : emits
```

## 3. Identity and tenancy tables

### users
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| name | text | Required |
| email | citext or text | Globally unique, normalized |
| password_hash | text | Argon2id encoded hash |
| email_verified_at | timestamptz nullable | |
| status | text | active, disabled, pending |
| created_at | timestamptz | |
| updated_at | timestamptz | |

Unique index on normalized email.

### tenants
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| name | text | |
| slug | text | Globally unique public identifier |
| currency | char(3) | ISO 4217 code |
| timezone | text | IANA timezone |
| status | text | active, suspended |
| created_at | timestamptz | |
| updated_at | timestamptz | |

### tenant_members
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| tenant_id | uuid FK | |
| user_id | uuid FK | |
| role | text | owner, admin, manager, staff |
| status | text | invited, active, suspended |
| joined_at | timestamptz nullable | |
| created_at | timestamptz | |

Constraints:
- Unique `(tenant_id, user_id)`.
- Index `(user_id, status)`.
- Index `(tenant_id, status)`.
- Ensure at least one active owner through application logic and appropriate transactional safeguards.

### invitations
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| tenant_id | uuid FK | |
| email | text | |
| role | text | |
| token_hash | text | Never store raw invitation token |
| expires_at | timestamptz | |
| accepted_at | timestamptz nullable | |
| revoked_at | timestamptz nullable | |
| created_by | uuid FK users | |
| created_at | timestamptz | |

### sessions
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| user_id | uuid FK | |
| token_hash | text unique | Hash of opaque session token |
| expires_at | timestamptz | |
| last_seen_at | timestamptz nullable | |
| revoked_at | timestamptz nullable | |
| created_at | timestamptz | |

## 4. Catalog tables

### categories
- `id uuid PK`
- `tenant_id uuid`
- `name text`
- `description text nullable`
- `created_at`, `updated_at timestamptz`

Unique `(tenant_id, name)` if category names must be unique within a business. Add composite uniqueness `(tenant_id, id)` for tenant-safe references.

### products
- `id uuid PK`
- `tenant_id uuid`
- `category_id uuid nullable`
- `name text`
- `description text nullable`
- `sku text`
- `price_minor bigint`
- `cost_price_minor bigint nullable`
- `track_inventory boolean`
- `low_stock_threshold numeric nullable`
- `status text`
- `created_at`, `updated_at timestamptz`
- `archived_at timestamptz nullable`

Constraints:
- `price_minor >= 0`.
- `cost_price_minor >= 0` when present.
- Unique `(tenant_id, sku)`.
- Composite FK `(tenant_id, category_id)` to categories `(tenant_id, id)`.

### product_variants
- `id uuid PK`
- `tenant_id uuid`
- `product_id uuid`
- `sku text`
- `attributes jsonb`
- `price_minor bigint nullable`
- `created_at`, `updated_at timestamptz`

Unique `(tenant_id, sku)` and composite FK to products.

### product_images
- `id uuid PK`
- `tenant_id uuid`
- `product_id uuid`
- `object_key text`
- `alt_text text nullable`
- `position integer`
- `created_at timestamptz`

Store object keys, not permanent assumptions about public URLs.

## 5. Inventory tables

### inventory
- `id uuid PK`
- `tenant_id uuid`
- `product_id uuid`
- `quantity_on_hand numeric`
- `quantity_reserved numeric`
- `updated_at timestamptz`

Unique `(tenant_id, product_id)`. Enforce non-negative values and `quantity_reserved <= quantity_on_hand` if the chosen reservation model requires it.

Available quantity is `quantity_on_hand - quantity_reserved`.

### stock_movements
- `id uuid PK`
- `tenant_id uuid`
- `product_id uuid`
- `movement_type text`
- `quantity_delta numeric`
- `reference_type text nullable`
- `reference_id uuid nullable`
- `reason text nullable`
- `created_by uuid nullable`
- `created_at timestamptz`

Treat this as an append-only ledger. Corrections should create compensating movements rather than editing old movements.

### stock_reservations
- `id uuid PK`
- `tenant_id uuid`
- `order_id uuid`
- `product_id uuid`
- `quantity numeric`
- `status text`
- `expires_at timestamptz nullable`
- `created_at timestamptz`
- `released_at timestamptz nullable`

Define reservation expiry and order cancellation behavior before implementation.

## 6. Customer and order tables

### customers
- `id uuid PK`
- `tenant_id uuid`
- `name text`
- `email text nullable`
- `phone text nullable`
- `address jsonb nullable`
- `notes text nullable`
- `created_at`, `updated_at timestamptz`
- `archived_at timestamptz nullable`

Index `(tenant_id, name)` and relevant normalized contact fields.

### orders
- `id uuid PK`
- `tenant_id uuid`
- `customer_id uuid nullable`
- `order_number text`
- `status text`
- `currency char(3)`
- `subtotal_minor bigint`
- `discount_minor bigint`
- `tax_minor bigint`
- `total_minor bigint`
- `notes text nullable`
- `created_by uuid nullable`
- `created_at`, `updated_at timestamptz`
- `cancelled_at timestamptz nullable`

Unique `(tenant_id, order_number)`. Check monetary values are non-negative and total calculations are consistent. Use a composite FK for customer/tenant consistency.

### order_items
- `id uuid PK`
- `tenant_id uuid`
- `order_id uuid`
- `product_id uuid nullable`
- `product_name_snapshot text`
- `sku_snapshot text nullable`
- `quantity numeric`
- `unit_price_minor bigint`
- `discount_minor bigint`
- `line_total_minor bigint`

Preserve snapshots even if a product is later renamed or archived. Use composite tenant-safe foreign keys for order and product references where product_id is present.

### order_status_history
- `id uuid PK`
- `tenant_id uuid`
- `order_id uuid`
- `old_status text nullable`
- `new_status text`
- `changed_by uuid nullable`
- `reason text nullable`
- `created_at timestamptz`

Append-only history of transitions.

## 7. Operations tables

### audit_logs
- `id uuid PK`
- `tenant_id uuid nullable` — nullable only for platform-level events
- `actor_user_id uuid nullable`
- `action text`
- `resource_type text`
- `resource_id uuid nullable`
- `metadata jsonb`
- `request_id text nullable`
- `created_at timestamptz`

Avoid putting secrets or unnecessary personal data in metadata.

### outbox_events
- `id uuid PK`
- `tenant_id uuid nullable`
- `event_type text`
- `aggregate_type text`
- `aggregate_id uuid`
- `payload jsonb`
- `status text` — pending, processing, processed, dead
- `attempts integer`
- `available_at timestamptz`
- `locked_at timestamptz nullable`
- `locked_by text nullable`
- `last_error text nullable`
- `created_at timestamptz`
- `processed_at timestamptz nullable`

Index pending work by `(status, available_at)` and design worker claiming to avoid multiple workers processing the same row concurrently.

### notification_logs
- `id uuid PK`
- `tenant_id uuid`
- `outbox_event_id uuid nullable`
- `channel text`
- `recipient text`
- `status text`
- `provider_reference text nullable`
- `error_message text nullable`
- `created_at timestamptz`
- `sent_at timestamptz nullable`

### idempotency_keys
- `id uuid PK`
- `tenant_id uuid`
- `actor_user_id uuid`
- `key text`
- `request_hash text`
- `response_status integer nullable`
- `response_body jsonb nullable`
- `resource_id uuid nullable`
- `expires_at timestamptz`
- `created_at timestamptz`

Unique `(tenant_id, actor_user_id, key)`. Reusing a key with a different request hash should return a conflict.

## 8. Important indexes

Create indexes based on actual query plans. Likely starting points:
- `tenant_members(user_id, status)`
- `products(tenant_id, status, created_at)`
- `products(tenant_id, sku)` unique
- `orders(tenant_id, created_at DESC)`
- `orders(tenant_id, status, created_at DESC)`
- `orders(tenant_id, order_number)` unique
- `customers(tenant_id, name)`
- `inventory(tenant_id, product_id)` unique
- `stock_movements(tenant_id, product_id, created_at DESC)`
- `outbox_events(status, available_at)`

## 9. Tenant isolation and RLS

Every tenant-owned query must include tenant scope. Consider enabling RLS on tenant-owned tables as a second line of defence.

If RLS is used:
- Set tenant context inside each transaction using transaction-local settings.
- Ensure pooled connections cannot retain a prior tenant context.
- Use a database role that does not bypass RLS for normal application traffic.
- Test both application-level scoping and RLS behavior.
- Do not assume RLS replaces membership and permission checks.

## 10. Migration plan

Suggested initial migration sequence:
1. users
2. tenants
3. tenant_members
4. sessions
5. invitations
6. categories
7. products
8. product_variants and product_images
9. customers
10. inventory
11. orders
12. order_items and order_status_history
13. stock_movements and stock_reservations
14. audit_logs
15. outbox_events and notification_logs
16. idempotency_keys

Each migration needs an up and down migration. Review destructive down migrations carefully.

## 11. Open design decisions

Resolve before finalizing production migrations:
- Integer-only or fractional inventory quantities?
- Are prices always in the tenant's default currency, or can a tenant sell in multiple currencies?
- Is stock reserved at order creation or deducted immediately?
- What is the cancellation and reservation-expiry policy?
- Are product variants independently stocked?
- Are customers globally deduplicated per tenant?
- Which address fields are required for delivery?
