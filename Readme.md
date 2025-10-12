# Delivery Management System (Go + PostgreSQL + Redis)

A backend service to manage delivery orders from creation through automatic status progression, with cancellation support, JWT auth, and admin/customer roles. Includes a background tracker goroutine to advance orders asynchronously.

## Features
- Order lifecycle: created → dispatched → in_transit → delivered, progressed asynchronously by a worker.
- Cancellation halts progression; terminal states respected.
- JWT auth, RBAC for admin vs customer, ownership checks on customer endpoints.
- PostgreSQL as source of truth; Redis for ephemeral status cache.
- Dockerized with docker-compose for DB, Redis, API.

## Quick start
1. Copy `.env.example` to `.env` and adjust connection strings.
2. Start stack:
   - docker compose -f docker-compose.dev.yml up --build.
3. Run tests:
   - run `go test ./...` from the project root.

## Configuration
- HTTP_ADDR, PG_URL, REDIS_ADDR, JWT_SECRET, TRACKING_TICK_SEC environment variables.

## API
- POST /v1/auth/register {email,password,role} → 200 {id}.
- POST /v1/auth/login {email,password} → 200 {token}.
- POST /v1/orders {item_desc} (Bearer token) → 200 order.
- GET /v1/orders (Bearer token) → 200 list own orders.
- GET /v1/orders/{id} (Bearer token) → 200 own order, 403 if not owner.
- POST /v1/orders/{id}/cancel (Bearer token) → 204.
- GET /v1/admin/orders?limit=N (Bearer token; admin) → 200 list.
- POST /v1/admin/orders/{id}/cancel (Bearer token; admin) → 204.

### Sample flows
1. Register customer, login to get token, create order, poll GET /v1/orders/{id} to observe status advancing on a tick.
2. Create order then cancel; verify status does not advance after multiple ticks.

## Architecture
- Layers: domain, repository (PostgreSQL + Redis), services (business logic), HTTP handlers, worker for background progression.
- Concurrency: tracker runs on a time.Ticker in a goroutine; graceful shutdown via context cancellation; optional worker pool for higher throughput.

## Testing
- Unit: user service, order service, status transition logic.
- Integration: lifecycle to delivered, cancellation invariant, idempotent ticks.
- Concurrency: tracker shutdown, cancelled orders ignored, race-safe updates.

## Security
- Passwords hashed with bcrypt; JWT HS256 with configurable secret and 24h expiry; role claims enforced at middleware and handlers.


