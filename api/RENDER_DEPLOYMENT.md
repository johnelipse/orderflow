# Deploying the OrderFlow API to Render

The API is ready for a Render **Web Service** using the Go runtime and a managed PostgreSQL database.

## Blueprint (recommended)

`api/render.yaml` defines the service and environment variables.

1. Push the repo to GitHub/GitLab.
2. In Render, create a **Blueprint** from the repository.
3. Set the unrendered `sync: false` environment values:
   - `DATABASE_URL` — from the Render PostgreSQL database (internal connection string)
   - `APP_URL` — public frontend URL, e.g. `https://orderflow-web.onrender.com`
   - `RESEND_API_KEY`, `RESEND_FROM_EMAIL` — needed for invitation emails
4. Render will run:
   - build: `go build -o bin/orderflow-api .`
   - pre-deploy migration: `go run ./migrations`
   - start: `./bin/orderflow-api`
5. Health check: `/api/v1/health`.

## Manual Web Service

If creating the service manually:

- **Runtime:** Go
- **Root directory:** `api`
- **Build command:** `go build -o bin/orderflow-api .`
- **Pre-deploy command:** `go run ./migrations`
- **Start command:** `./bin/orderflow-api`
- **Health check path:** `/api/v1/health`

Environment variables:

| Key | Value |
| --- | --- |
| `APP_ENV` | `production` |
| `GIN_MODE` | `release` |
| `DATABASE_URL` | Render Postgres connection string |
| `SECRET_KEY` | long random value |
| `APP_URL` | public web app URL |
| `COOKIE_SECURE` | `true` |
| `COOKIE_SAMESITE` | `none` when web/API are on different sites |
| `RESEND_API_KEY` | Resend API key |
| `RESEND_FROM_EMAIL` | verified sender email |
| `RESEND_FROM_NAME` | `OrderFlow` |
| `OUTBOX_WORKER_ENABLED` | `true` |
| `OUTBOX_POLL_INTERVAL` | `2s` |
| `OUTBOX_BATCH_SIZE` | `20` |
| `OUTBOX_MAX_ATTEMPTS` | `5` |
| `OUTBOX_STALE_AFTER` | `5m` |

- `PORT` is injected automatically by Render and read by the app; don’t set it manually.
- The config also accepts the legacy `DATABASEURL` name.

## Frontend proxy

Set the web app environment variable:

```env
BACKEND_API_URL=https://<your-render-api-host>/api/v1
```

The browser continues calling `/api/...` on the web app; Next.js proxies to Render and forwards cookies.

## Notes

- `outbox_events` are processed by the worker started inside the API process; keep `OUTBOX_WORKER_ENABLED=true` on the single web service.
- Do not commit `.env` files. Render environment variables replace them.
- `render.yaml` and this guide are new; no deploy/push was performed here.
