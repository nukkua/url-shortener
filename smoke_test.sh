#!/usr/bin/env bash
set -euo pipefail

PORT=18080
BASE="http://localhost:$PORT"
BINARY="./url_shortener_smoke"

cleanup() {
    if [[ -n "${SERVER_PID:-}" ]]; then
        kill "$SERVER_PID" 2>/dev/null || true
        wait "$SERVER_PID" 2>/dev/null || true
    fi
    rm -f "$BINARY"
}
trap cleanup EXIT

echo "==> building binary"
go build -o "$BINARY" main.go

echo "==> starting server on port $PORT"
PORT=$PORT "$BINARY" &
SERVER_PID=$!

echo "==> waiting for server"
for i in {1..30}; do
    if curl -s "$BASE/" >/dev/null 2>&1; then
        break
    fi
    sleep 0.1
done

echo "==> testing POST /shorten"
RESPONSE=$(curl -s -X POST "$BASE/shorten" \
    -H "Content-Type: application/json" \
    -d '{"url":"https://example.com"}')

echo "response: $RESPONSE"
CODE=$(echo "$RESPONSE" | grep -o '"code":"[^"]*' | cut -d'"' -f4)

if [[ -z "$CODE" ]]; then
    echo "FAIL: could not extract code"
    exit 1
fi
echo "code: $CODE"

if [[ ${#CODE} -ne 8 ]]; then
    echo "FAIL: expected code length 8, got ${#CODE}"
    exit 1
fi

echo "==> testing redirect"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/$CODE")
echo "status code: $HTTP_CODE"

if [[ "$HTTP_CODE" != "302" ]]; then
    echo "FAIL: expected 302, got $HTTP_CODE"
    exit 1
fi

LOCATION=$(curl -s -I "$BASE/$CODE" | grep -i '^location:' | cut -d' ' -f2- | tr -d '\r')
echo "location header: $LOCATION"

if [[ "$LOCATION" != "https://example.com" ]]; then
    echo "FAIL: expected redirect to https://example.com, got $LOCATION"
    exit 1
fi

echo "==> testing missing code returns 404"
MISSING=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/notfound")
if [[ "$MISSING" != "404" ]]; then
    echo "FAIL: expected 404 for missing code, got $MISSING"
    exit 1
fi

echo "==> all smoke tests passed"
