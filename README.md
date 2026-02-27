# go-ecom-api

A REST API for an e-commerce backend built with Go. Handles products and order placement with PostgreSQL for persistence.

## Tech Stack

- **Go** — standard library HTTP server
- **chi** — lightweight router
- **pgx** — PostgreSQL driver
- **sqlc** — type-safe SQL query generation
- **goose** — database migrations

## Project Structure

```
cmd/
  main.go          # Entry point, DB connection, server bootstrap
  api.go           # Router setup, middleware, route registration

internal/
  products/
    handlers.go    # HTTP handlers for product endpoints
    service.go     # Business logic + Service interface
  orders/
    handlers.go    # HTTP handlers for order endpoints
    service.go     # Business logic, transaction handling
    types.go       # Request/response types
  adapters/
    postgresql/
      migrations/  # Goose SQL migration files
      sqlc/        # sqlc-generated DB layer (do not edit)
  env/             # Env var helpers
  json/            # JSON read/write helpers
```

## How It Works

Requests flow through three layers:

```
HTTP Handler → Service → sqlc Queries (DB)
```

- **Handlers** decode the request, call the service, and write the response
- **Services** contain business logic (validation, idempotency, transactions)
- **sqlc layer** is generated from SQL — type-safe, no ORM

Orders use a **database transaction**: the order row and all order items are inserted atomically. If any step fails, the transaction rolls back.

## Running Locally

**Prerequisites:** Docker, Go 1.21+, goose, sqlc

### 1. Start the database

```bash
docker compose up -d
```

### 2. Set up environment

```bash
cp .env.example .env  # or create .env manually
```

`.env` contents:

```env
GOOSE_DBSTRING="host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"
GOOSE_DRIVER=postgres
GOOSE_MIGRATION_DIR=./internal/adapters/postgresql/migrations
```

### 3. Run migrations

```bash
source .env && goose up
```

### 4. Start the server

```bash
go run ./cmd
```

Server runs on `http://localhost:8080`.

## API Endpoints

### Health

```
GET /health
```

### Products

| Method | Path                     | Description           |
|--------|--------------------------|-----------------------|
| GET    | `/products`              | List all products     |
| GET    | `/products/{id}`         | Get product by ID     |
| GET    | `/products/name/{name}`  | Get product by name   |
| POST   | `/products`              | Create a product      |

**Create product request body:**
```json
{
  "name": "Widget",
  "price_in_centers": 999,
  "quantity": 50
}
```
> Prices are stored in cents — `999` = $9.99

**Create product** is idempotent: if a product with the same name already exists, it returns the existing one instead of creating a duplicate.

### Orders

| Method | Path      | Description     |
|--------|-----------|-----------------|
| POST   | `/orders` | Place an order  |

**Place order request body:**
```json
{
  "customer_id": 1,
  "items": [
    {
      "product_id": 1,
      "quantity": 2,
      "price_in_centers": 999
    }
  ]
}
```

The order endpoint validates that:
- `customer_id` is provided
- At least one item is in the order
- Each product exists and has sufficient quantity in stock

## Database Schema

```
products
  id              BIGSERIAL PK
  name            TEXT NOT NULL
  price_in_centers INTEGER NOT NULL
  quantity        INTEGER NOT NULL DEFAULT 0
  created_at      TIMESTAMPTZ

orders
  id              BIGSERIAL PK
  customer_id     BIGINT NOT NULL
  created_at      TIMESTAMPTZ

order_items
  id              BIGSERIAL PK
  order_id        BIGINT FK → orders.id
  product_id      BIGINT
  quantity        INTEGER
  price_in_centers INTEGER
```

## Regenerating the DB Layer

If you modify `queries.sql` or the migrations, regenerate the sqlc code:

```bash
sqlc generate
```
