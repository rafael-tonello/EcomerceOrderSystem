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
- MongoDB 7
- RabbitMQ 3 (management image)
- Docker + Docker Compose

## Project Structure

```text
cmd/api/                               # Application entrypoint
internal/domain/order/                 # Domain model and business rules
internal/application/usecases/         # Application services
internal/application/ports/            # Hexagonal ports
internal/adapters/http/                # Gin handlers, router, middleware
internal/adapters/persistence/mongo/   # MongoDB repository adapter
internal/adapters/messaging/rabbitmq/  # RabbitMQ publisher adapter
internal/config/                       # Environment-driven config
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

2. Start all services (app + MongoDB + RabbitMQ):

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

5. Stop all services:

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
