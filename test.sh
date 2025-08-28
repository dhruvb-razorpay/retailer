#!/usr/bin/env bash
set -euo pipefail

ROOT="/Users/dhruv.b/Desktop/goproject"
LOG="/tmp/server.log"

# 1) Ensure .env exists (customize if needed)
if [ ! -f "$ROOT/.env" ]; then
  cat > "$ROOT/.env" << 'EOF'
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=retailer
DB_PASSWORD=retailer_pass123!
DB_NAME=retailer
RETAILER_TOKEN=changeme-token
EOF
  echo "Created $ROOT/.env"
fi

# 2) Validate DB connectivity (requires DB/user already created)
set +e
set -a; source "$ROOT/.env"; set +a
MYSQL_PWD="$DB_PASSWORD" mysql -h"$DB_HOST" -u"$DB_USER" -P"$DB_PORT" -e "SELECT 1" >/dev/null 2>&1
DB_OK=$?
set -e
if [ $DB_OK -ne 0 ]; then
  echo "ERROR: Cannot connect to MySQL with .env creds (user=$DB_USER)."
  echo "Ensure DB and user exist, or run one-time (with root password):"
  echo "  mysql -uroot -p -h127.0.0.1 -P3306 -e \"CREATE DATABASE IF NOT EXISTS retailer; CREATE USER IF NOT EXISTS 'retailer'@'localhost' IDENTIFIED BY 'retailer_pass123!'; GRANT ALL PRIVILEGES ON retailer.* TO 'retailer'@'localhost'; FLUSH PRIVILEGES;\""
  exit 1
fi

# 3) Build once to catch issues early
( cd "$ROOT" && go build ./... )

# 4) Start server
PID=$(lsof -nP -iTCP:8080 -sTCP:LISTEN -t 2>/dev/null || true)
if [ -n "${PID}" ]; then
  kill -9 "${PID}"
fi
nohup bash -lc "set -a; source '$ROOT/.env'; set +a; go run '$ROOT/cmd/server'" > "$LOG" 2>&1 &
SERVER_PID=$!
echo "Server starting (pid=$SERVER_PID). Logs: $LOG"

# Wait until listening or timeout
for i in $(seq 1 20); do
  sleep 0.5
  lsof -nP -iTCP:8080 -sTCP:LISTEN -t >/dev/null 2>&1 && break
  if [ $i -eq 20 ]; then
    echo "Server failed to start. Last logs:"
    tail -n 100 "$LOG"
    exit 1
  fi
done

echo "Server is up."

# 5) Test APIs
BASE="http://127.0.0.1:8080"
TS=$(date +%s)

echo "Create product..."
RESP=$(curl -s -X POST "$BASE/product" -H 'Content-Type: application/json' \
  -d "{\"product_name\":\"bottle-$TS\",\"price\":50,\"quantity\":40}")
echo "$RESP" | tee /tmp/prod.json

# Extract product id (jq if present, else sed)
PROD_ID=$(jq -r '.id' /tmp/prod.json 2>/dev/null || sed -n 's/.*"id":"\([^"]*\)".*/\1/p' /tmp/prod.json)
if [ -z "$PROD_ID" ] || [ "$PROD_ID" = "null" ]; then
  echo "Failed to parse product id. Response:"
  cat /tmp/prod.json
  exit 1
fi
echo "PROD_ID=$PROD_ID"

echo "Get product by id..."
curl -s "$BASE/product/$PROD_ID" | tee /tmp/prod_get.json

echo "List products..."
curl -s "$BASE/products" | tee /tmp/products.json

echo "Update product..."
curl -s -X PATCH "$BASE/product/$PROD_ID" -H 'Content-Type: application/json' \
  -d '{"price":60,"quantity":4}' | tee /tmp/prod_patch.json

echo "Place order..."
RESP=$(curl -s -X POST "$BASE/order" -H 'Content-Type: application/json' \
  -d "{\"customer_id\":\"CST12345\",\"product_id\":\"$PROD_ID\",\"quantity\":1}")
echo "$RESP" | tee /tmp/order.json

ORDER_ID=$(jq -r '.id' /tmp/order.json 2>/dev/null || sed -n 's/.*"id":"\([^"]*\)".*/\1/p' /tmp/order.json)
if [ -z "$ORDER_ID" ] || [ "$ORDER_ID" = "null" ]; then
  echo "Failed to parse order id. Response:"
  cat /tmp/order.json
  exit 1
fi
echo "ORDER_ID=$ORDER_ID"

echo "Get order by id..."
curl -s "$BASE/order/$ORDER_ID" | tee /tmp/order_get.json

echo "Customer order history..."
curl -s "$BASE/customers/CST12345/orders" | tee /tmp/customer_orders.json

echo "Retailer orders (token)..."
curl -s -H "Authorization: Bearer $RETAILER_TOKEN" "$BASE/retailer/orders" | tee /tmp/retailer_orders.json

echo "Cooldown check (should error if within 5 minutes)..."
curl -s -X POST "$BASE/order" -H 'Content-Type: application/json' \
  -d "{\"customer_id\":\"CST12345\",\"product_id\":\"$PROD_ID\",\"quantity\":1}" | tee /tmp/order_cooldown.json

echo
echo "Done. Logs at $LOG"