# Orders Service

Backend service for e-commerce order management built with Go + Gin, MongoDB, and RabbitMQ using Hexagonal Architecture.

## Features

- Create orders
- Get order by ID
- Update order status
- Publish order status change event to RabbitMQ
- Health endpoint
- Structured request logging with request ID propagation

Order statuses are normalized in English:

- created
- processing
- shipped
- delivered

Allowed transitions:

- created -> processing
- processing -> shipped
- shipped -> delivered

## Tech Stack

- Go 1.23
- Gin
- Vue 3 + Vite
- MongoDB 7
- RabbitMQ 3 (management image)
- Docker + Docker Compose

## Project Structure

```text
cmd/api/                               # Application entrypoint
cmd/notify-consumer/                   # Terminal consumer for RabbitMQ notifications
internal/domain/order/                 # Domain model and business rules
internal/application/usecases/         # Application services
internal/application/ports/            # Hexagonal ports
internal/adapters/http/                # Gin handlers, router, middleware
internal/adapters/persistence/mongo/   # MongoDB repository adapter
internal/adapters/messaging/rabbitmq/  # RabbitMQ publisher adapter
internal/config/                       # Environment-driven config
UI/                                    # Vue.js user interface
scripts/apitestsutils/                 # Curl helper scripts
scripts/coverage_gate.sh               # Coverage gate script
```

## Prerequisites

- Docker and Docker Compose installed
- Optional (local run): Go 1.23+

## Environment Variables

Create your local env file:

```bash
cp .env.example .env
```

Main variables from `.env.example`:

- APP_ENV
- APP_PORT
- UI_PORT
- VITE_API_BASE_PATH
- VITE_API_PROXY_TARGET
- VITE_NOTIFY_REFRESH_MS
- MONGO_PORT
- MONGO_DATABASE
- MONGO_ROOT_USERNAME
- MONGO_ROOT_PASSWORD
- RABBITMQ_AMQP_PORT
- RABBITMQ_HTTP_PORT
- RABBITMQ_DEFAULT_USER
- RABBITMQ_DEFAULT_PASS
- RABBITMQ_EXCHANGE
- RABBITMQ_QUEUE
- RABBITMQ_ROUTING_KEY

## Run With Docker Compose

1. Start infrastructure only (MongoDB + RabbitMQ):

```bash
docker compose -f docker-compose.yml up -d mongo rabbitmq
```

2. Start all services (app + UI + MongoDB + RabbitMQ):

```bash
docker compose -f docker-compose.yml up -d --build
```

3. Check running containers:

```bash
docker compose -f docker-compose.yml ps
```

4. Validate health:

```bash
curl -i http://localhost:8080/health
```

Expected body:

```json
{"service":"orders-api","status":"ok"}
```

5. Open the UI:

```text
http://localhost:5173
```

6. Stop all services:

```bash
docker compose -f docker-compose.yml down
```

## Run Locally (Without App Container)

1. Start only dependencies:

```bash
docker compose -f docker-compose.yml up -d
```

2. Run API locally:

```bash
go run ./cmd/api
```

## API Endpoints

### Health

- GET /health

### Create Order

- POST /orders

Request example:

```json
{
  "customer_id": "customer-123",
  "items": [
    {
      "sku": "sku-1",
      "name": "Keyboard",
      "quantity": 1,
      "unit_price": 350.0
    }
  ]
}
```

### Get Order By ID

- GET /orders/:id

### List Orders By Status

- GET /orders?status={created|processing|shipped|delivered}

### Update Order Status

- PATCH /orders/:id/status

Request example:

```json
{
  "status": "processing"
}
```

## Swagger / OpenAPI

- OpenAPI spec: GET /openapi.yaml
- Swagger UI: GET /swagger

After starting the API, open:

- http://localhost:8080/swagger

Swagger UI is configured to load the local spec from `/openapi.yaml`.

## Vue UI

The UI is served by the `ui` service and lives entirely under `UI/`.

Supported flows:

- Create order
- Get order by ID
- Update order status
- List orders by status

Runtime behavior:

- The UI calls `/api/*` paths.
- Vite proxy forwards `/api` to the backend (`app:8080` in Docker).
- This avoids browser CORS issues in local development.

## Notify Viewer

The same UI app includes a passive notify viewer screen for wallboard/full-screen usage.

- Viewer URL: `http://localhost:5173/viewer`
- No user controls in viewer mode
- Auto-refresh polls order updates using status-filter endpoints
- Refresh interval is configurable with `VITE_NOTIFY_REFRESH_MS` (default `8000` ms)

## Terminal Notification Consumer

You can run a simple terminal-based Go consumer that listens to the same RabbitMQ notification queue:

```bash
go run ./cmd/notify-consumer
```

Expected behavior:

- Connects to RabbitMQ using `RABBITMQ_URL`
- Ensures exchange/queue/binding exist
- Consumes queue messages and prints status-changed notifications to stdout
- Stops gracefully on Ctrl+C

## Quick API Test Scripts

You can use helper scripts in `scripts/apitestsutils/`:

- `scripts/apitestsutils/healthcheck.sh`
- `scripts/apitestsutils/create_order.sh`
- `scripts/apitestsutils/get_order.sh`
- `scripts/apitestsutils/update_order_status.sh`

Examples:

```bash
./scripts/apitestsutils/healthcheck.sh
./scripts/apitestsutils/create_order.sh
./scripts/apitestsutils/get_order.sh <order_id>
./scripts/apitestsutils/update_order_status.sh <order_id> shipped
```

## RabbitMQ Event Contract

Published on successful status updates:

```json
{
  "event_type": "order.status_changed",
  "order_id": "<order_id>",
  "previous_status": "created",
  "new_status": "processing",
  "changed_at": "2026-03-30T00:00:00Z",
  "trace_id": "<optional>"
}
```

Default exchange/queue/routing key values are controlled by env vars.

## Tests and Coverage

Run all tests:

```bash
go test ./...
```

Run coverage gate (default threshold 60%):

```bash
./scripts/coverage_gate.sh
```

Optional custom threshold:

```bash
COVERAGE_THRESHOLD=70 ./scripts/coverage_gate.sh
```

## Operational Notes

- MongoDB is exposed on localhost:27017 by default.
- RabbitMQ AMQP is exposed on localhost:5672 by default.
- RabbitMQ management UI is available on http://localhost:15672 (default user/pass from .env).
