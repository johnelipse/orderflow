# OrderFlow — API Specification

**Base path:** `/api/v1`  
**Style:** REST/JSON  
**Authentication:** Opaque server-managed session cookie  
**Status:** Initial contract; publish the canonical OpenAPI document alongside implementation.

## 1. API conventions

### Headers
- `Content-Type: application/json`
- `Accept: application/json`
- `X-Request-ID`: optional client correlation ID; server validates or replaces it.
- `Idempotency-Key`: required for order creation and other non-idempotent operations where retries are possible.
- CSRF token/header: required according to the chosen cookie-based CSRF strategy.

Tenant selection may use a tenant slug or ID in the route, for example `/tenants/{tenantID}/orders`. The server must verify that the authenticated user is an active member. A tenant identifier is never authorization by itself.

### Success response
```json
{
  "data": {},
  "meta": {}
}
```

### Error response
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request contains invalid fields.",
    "details": [
      {"field": "name", "message": "Name is required."}
    ],
    "request_id": "req_..."
  }
}
```

### Status codes
- `200`: successful read or update.
- `201`: resource created.
- `202`: accepted for asynchronous processing.
- `204`: successful operation with no response body.
- `400`: malformed request.
- `401`: unauthenticated.
- `403`: authenticated but not permitted.
- `404`: resource not found or intentionally concealed across tenant boundaries.
- `409`: state conflict, duplicate idempotency key with different payload, or uniqueness conflict.
- `422`: semantically invalid operation.
- `429`: rate limited.
- `500`: unexpected server error.

Do not expose SQL errors, stack traces or internal implementation details.

## 2. Authentication

| Method | Path | Description |
|---|---|---|
| POST | `/auth/register` | Register account |
| POST | `/auth/login` | Create session |
| POST | `/auth/logout` | Revoke current session |
| GET | `/auth/me` | Current user and session |
| POST | `/auth/forgot-password` | Request reset |
| POST | `/auth/reset-password` | Complete reset |
| POST | `/auth/verify-email` | Verify email |

### Register request
```json
{
  "name": "Jane Example",
  "email": "jane@example.com",
  "password": "a-long-user-chosen-password"
}
```

### Login request
```json
{
  "email": "jane@example.com",
  "password": "a-long-user-chosen-password"
}
```

On successful login, set the session cookie. Do not return the raw session token in JSON.

## 3. Tenants and membership

| Method | Path | Description |
|---|---|---|
| POST | `/tenants` | Create business |
| GET | `/tenants` | List user's businesses |
| GET | `/tenants/{tenantID}` | Get business |
| PATCH | `/tenants/{tenantID}` | Update business |
| GET | `/tenants/{tenantID}/members` | List members |
| POST | `/tenants/{tenantID}/invitations` | Invite member |
| POST | `/invitations/accept` | Accept invitation |
| PATCH | `/tenants/{tenantID}/members/{memberID}` | Change role/status |
| DELETE | `/tenants/{tenantID}/members/{memberID}` | Revoke membership |

### Create tenant request
```json
{
  "name": "Example Boutique",
  "slug": "example-boutique",
  "currency": "UGX",
  "timezone": "Africa/Kampala"
}
```

## 4. Products and categories

| Method | Path | Description |
|---|---|---|
| GET | `/tenants/{tenantID}/categories` | List categories |
| POST | `/tenants/{tenantID}/categories` | Create category |
| PATCH | `/tenants/{tenantID}/categories/{categoryID}` | Update category |
| GET | `/tenants/{tenantID}/products` | List/search products |
| POST | `/tenants/{tenantID}/products` | Create product |
| GET | `/tenants/{tenantID}/products/{productID}` | Get product |
| PATCH | `/tenants/{tenantID}/products/{productID}` | Update product |
| DELETE | `/tenants/{tenantID}/products/{productID}` | Archive product |

### Create product request
```json
{
  "name": "Classic T-Shirt",
  "sku": "TSHIRT-001",
  "category_id": "00000000-0000-0000-0000-000000000000",
  "description": "Cotton shirt",
  "price_minor": 25000,
  "cost_price_minor": 15000,
  "track_inventory": true,
  "low_stock_threshold": 5
}
```

The example amount assumes the chosen UGX storage convention. Document currency units clearly in the implementation.

### List query parameters
- `page`
- `limit`
- `search`
- `status`
- `category_id`
- `sort`
- `direction`

Validate and cap page size.

## 5. Inventory

| Method | Path | Description |
|---|---|---|
| GET | `/tenants/{tenantID}/inventory` | List inventory |
| GET | `/tenants/{tenantID}/inventory/low-stock` | Low-stock items |
| POST | `/tenants/{tenantID}/inventory/adjustments` | Adjust stock |
| GET | `/tenants/{tenantID}/inventory/movements` | Movement history |

### Adjustment request
```json
{
  "product_id": "00000000-0000-0000-0000-000000000000",
  "quantity_delta": 12,
  "reason": "Opening stock count"
}
```

The backend validates permission, tenant ownership, quantity rules and records a stock movement in the same transaction.

## 6. Customers

| Method | Path | Description |
|---|---|---|
| GET | `/tenants/{tenantID}/customers` | List customers |
| POST | `/tenants/{tenantID}/customers` | Create customer |
| GET | `/tenants/{tenantID}/customers/{customerID}` | Get customer |
| PATCH | `/tenants/{tenantID}/customers/{customerID}` | Update customer |
| DELETE | `/tenants/{tenantID}/customers/{customerID}` | Archive customer |
| POST | `/tenants/{tenantID}/customers/{customerID}/restore` | Restore customer |
| GET | `/tenants/{tenantID}/customers/{customerID}/orders` | Customer order history |

Customer list and history endpoints are paginated. Owners, admins and managers can create, update, archive and restore customers; all active members can read customer records. Archived customers remain visible on historical orders but cannot be selected for new orders.

## 7. Orders

| Method | Path | Description |
|---|---|---|
| GET | `/tenants/{tenantID}/orders` | List/search orders |
| POST | `/tenants/{tenantID}/orders` | Create order |
| GET | `/tenants/{tenantID}/orders/{orderID}` | Get order |
| POST | `/tenants/{tenantID}/orders/{orderID}/confirm` | Confirm order |
| POST | `/tenants/{tenantID}/orders/{orderID}/transition` | Validated status transition |
| POST | `/tenants/{tenantID}/orders/{orderID}/cancel` | Cancel order |
| GET | `/tenants/{tenantID}/orders/{orderID}/invoice` | Invoice representation/PDF |

### Create order request
```json
{
  "customer_id": "00000000-0000-0000-0000-000000000000",
  "currency": "UGX",
  "items": [
    {
      "product_id": "00000000-0000-0000-0000-000000000000",
      "quantity": 2
    }
  ],
  "notes": "Deliver in the afternoon"
}
```

The client does not submit authoritative prices, subtotal or total. The backend reads current authorized product data and calculates the order.

### Idempotency
Send a unique `Idempotency-Key` header when creating an order. The server stores the key, tenant, actor and request hash for 24 hours. A repeated request with the same key and same payload returns the original success or error result; a key reused with a different payload returns `409 Conflict`. If the first request is still processing, retries receive `409 Conflict` and can be repeated after it completes.

## 8. Analytics

| Method | Path | Description |
|---|---|---|
| GET | `/tenants/{tenantID}/analytics/overview` | Summary cards |
| GET | `/tenants/{tenantID}/analytics/sales` | Sales time series |
| GET | `/tenants/{tenantID}/analytics/products` | Product performance |
| GET | `/tenants/{tenantID}/analytics/orders` | Order statistics |
| GET | `/tenants/{tenantID}/analytics/export/sales` | CSV: daily completed sales by currency |
| GET | `/tenants/{tenantID}/analytics/export/orders` | CSV: one row per order |
| GET | `/tenants/{tenantID}/analytics/export/products` | CSV: product units and revenue |

Exports are available to active owners, admins and managers. They accept optional `start_date` and `end_date` (`YYYY-MM-DD`, inclusive, UTC day boundaries); the orders export also accepts `status`. Monetary columns are integer minor units and are named accordingly:

- `gross_sales_minor`: order subtotal before discounts.
- `discounts_minor`: order-level discount.
- `tax_minor`: order tax.
- `net_sales_minor`: stored order total (gross sales minus discounts plus tax).
- `average_order_value_minor` (sales export): `net_sales_minor / completed_orders`.
- `item_revenue_minor` (products export): sum of line totals after line-level discounts on completed orders.

Sales and product exports include completed orders only; the orders export includes all statuses unless filtered. CSV files include a UTF-8 BOM and guard text cells against spreadsheet formula injection. Each export records a `report.exported` audit log entry.

Date filters should use explicit ISO-8601 dates/timestamps. Define reporting boundaries using the tenant's configured timezone.

## 9. Health and operations

| Method | Path | Description |
|---|---|---|
| GET | `/health/live` | Process liveness |
| GET | `/health/ready` | Dependency readiness |
| GET | `/metrics` | Internal metrics endpoint, protected as appropriate |

## 10. WebSocket contract (later phase)

Suggested endpoint: `/api/v1/ws`

Example event:
```json
{
  "type": "order.updated",
  "event_id": "uuid",
  "tenant_id": "uuid",
  "occurred_at": "2026-01-01T10:00:00Z",
  "data": {
    "order_id": "uuid",
    "status": "processing"
  }
}
```

The server must authenticate and authorize subscriptions. Do not trust a tenant ID in a client message to grant access.

## 11. API implementation rules

- Validate all path parameters, query parameters and request bodies.
- Enforce authorization in the service or middleware layer, not only the UI.
- Use request contexts and bounded timeouts.
- Use parameterized SQL.
- Return stable error codes.
- Paginate list endpoints.
- Add OpenAPI examples and schemas.
- Do not return password hashes, session hashes or invitation token hashes.
- Avoid leaking whether a resource exists in another tenant.
