# Retailer Service (Go + Gin + Gorm + MySQL)

A simple retailer backend that supports products and orders with customer-level 5‑minute cooldown, MySQL persistence (via Gorm), per-key mutex for safe concurrent stock updates, and token-protected retailer reporting endpoints.

## Tech Stack
- Go (Gin web framework)
- MySQL (Gorm ORM)
- Minimal token-based auth for retailer reporting endpoints

## Features
- Create/Update/List products
- Place orders with customer-level 5‑minute cooldown
- Customer order history
- Retailer orders report (protected by bearer token)
- Concurrency-safe stock updates (keyed mutex + transaction)
- Panic-safe middleware and structured error responses

## Project Structure
```
cmd/server/            # main entrypoint
config/                # config loader (.env + env vars)
internal/db/           # DB connection
internal/models/       # Gorm models
internal/repositories/ # DB access layer
internal/services/     # business logic
internal/handlers/     # HTTP handlers
internal/router/       # routes and middleware
internal/middleware/   # auth & recovery
internal/utils/        # helpers (ids, mutex, response)
```

## Prerequisites
- Go 1.22+
- MySQL 8+

## Setup
1) Create database and an app user (recommended)
```sql
CREATE DATABASE IF NOT EXISTS retailer CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'retailer'@'localhost' IDENTIFIED BY 'retailer_pass123!';
GRANT ALL PRIVILEGES ON retailer.* TO 'retailer'@'localhost';
FLUSH PRIVILEGES;
```

2) Create `.env` in the project root
```env
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=retailer
DB_PASSWORD=retailer_pass123!
DB_NAME=retailer
RETAILER_TOKEN=changeme-token
```
Note: If any value contains spaces, wrap it in quotes.

3) Build
```bash
go build ./...
```

## Run
- Simple (from project root):
```bash
set -a; source .env; set +a; go run ./cmd/server
```

- Background with logs:
```bash
nohup bash -lc 'set -a; source .env; set +a; go run ./cmd/server' > /tmp/server.log 2>&1 &
sleep 1; tail -n 50 /tmp/server.log
```

## API Reference (examples)

### 1) Create Product
POST `/product`
```json
{
  "product_name": "bottle",
  "price": 50,
  "quantity": 40
}
```
Response
```json
{
  "id": "PROD12345",
  "product_name": "bottle",
  "price": 50,
  "quantity": 40,
  "message": "product successfully added"
}
```

### 2) Update Product
PATCH `/product/:id`
```json
{
  "price": 60,
  "quantity": 4
}
```
Response
```json
{
  "id": "PROD12345",
  "product_name": "bottle",
  "price": 60,
  "quantity": 4
}
```

### 3) Get Product by ID
GET `/product/:id`

### 4) List Products
GET `/products`
Response
```json
{
  "products": [
    {"id":"PROD12345","product_name":"bottle","price":60,"quantity":4},
    {"id":"PROD45545","product_name":"basket","price":100,"quantity":4}
  ]
}
```

### 5) Place Order (5‑min cooldown per customer)
POST `/order`
```json
{
  "customer_id": "CST12345",
  "product_id": "PROD12345",
  "quantity": 1
}
```
Response
```json
{
  "id": "ORD1234",
  "product_id": "PROD12345",
  "quantity": 1,
  "status": "order placed"
}
```
Status can be: "order placed" | "processed" | "failed" (in this service, we set "order placed" on insert).

### 6) Get Order by ID
GET `/order/:id`

### 7) Customer Order History
GET `/customers/:id/orders`

### 8) Retailer Orders (token-protected)
GET `/retailer/orders`
- Requires header: `Authorization: Bearer <RETAILER_TOKEN>`

## Quick Test (curl)
```bash
# Create unique product and capture id
TS=$(date +%s)
curl -s -X POST :8080/product -H 'Content-Type: application/json' \
  -d "{\"product_name\":\"bottle-$TS\",\"price\":50,\"quantity\":40}" | tee /tmp/prod.json
PROD_ID=$(jq -r .id /tmp/prod.json 2>/dev/null || sed -n 's/.*"id":"\([^\"]*\)".*/\1/p' /tmp/prod.json)

echo "List products" && curl -s :8080/products

echo "Update product" && curl -s -X PATCH :8080/product/$PROD_ID -H 'Content-Type: application/json' \
  -d '{"price":60,"quantity":4}'

echo "Place order" && CUST_ID="CST$RANDOM$RANDOM" && \
curl -s -X POST :8080/order -H 'Content-Type: application/json' \
  -d "{\"customer_id\":\"$CUST_ID\",\"product_id\":\"$PROD_ID\",\"quantity\":1}"

echo "Retailer orders" && curl -s -H "Authorization: Bearer $RETAILER_TOKEN" :8080/retailer/orders
```

## Cooldown Semantics
- After a successful order for a customer, any subsequent order from the same customer is rejected for 5 minutes (per-customer keyed mutex used to enforce and prevent race conditions).

## Concurrency & Consistency
- Per-product keyed mutex prevents concurrent stock mutations on the same product.
- Gorm transaction ensures re-read of product and atomic stock decrement + order insert.

## Troubleshooting
- Access denied / wrong user
  - Verify `.env` and DB user
  - Test creds: `MYSQL_PWD="$DB_PASSWORD" mysql -h"$DB_HOST" -u"$DB_USER" -P"$DB_PORT" -e "SELECT 1"`
- Values with spaces in `.env`
  - Wrap in quotes, e.g. `DB_PASSWORD="My Password"`
- Zero-date error for `orders.created_at`
  - Ensure column default: `ALTER TABLE orders MODIFY COLUMN created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP;`
  - Clean bad rows: `UPDATE orders SET created_at=NOW() WHERE created_at IS NULL OR created_at IN ('0000-00-00','0000-00-00 00:00:00');`
- Port in use / server not starting
  - Check: `lsof -nP -iTCP:8080 -sTCP:LISTEN`
  - Logs: `tail -n 100 /tmp/server.log`



