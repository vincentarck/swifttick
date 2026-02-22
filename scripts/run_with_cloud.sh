#!/bin/bash

# Script to run the app connected to Cloud SQL via Proxy

CONNECTION_NAME="feisty-coder-478022-q8:asia-southeast2:swifttick-db-primary"

echo "🚀 Starting Cloud SQL Proxy..."
cloud-sql-proxy $CONNECTION_NAME --port 5433 > proxy.log 2>&1 &
PROXY_PID=$!

function cleanup {
    echo "🛑 Stopping proxy..."
    kill $PROXY_PID
}
trap cleanup EXIT

echo "⏳ Waiting for proxy..."
sleep 3

echo "✅ App is connecting to Cloud SQL (127.0.0.1:5433)"
echo "📝 Logs are being written to proxy.log"

# Load Env (Simulated)
export DATABASE_URL="postgres://swifttick:$(read -s -p "Enter DB Password: " PWD && echo $PWD)@127.0.0.1:5433/swifttick?sslmode=disable"
export SERVER_PORT=8080

go run cmd/server/main.go
