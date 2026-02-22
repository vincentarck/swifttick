#!/bin/bash
set -e

# Configuration
INSTANCE_CONNECTION_NAME="feisty-coder-478022-q8:asia-southeast2:swifttick-db-primary"
DB_USER="swifttick"
DB_NAME="swifttick"
CREDENTIALS_FILE="credentials.json" # Optional if using gcloud auth

echo "🔌 setup Cloud SQL Proxy connection..."

# Check if cloud-sql-proxy is installed (Best Practice for secure connection)
if ! command -v cloud-sql-proxy &> /dev/null; then
    echo "📦 Downloading cloud-sql-proxy..."
    curl -o cloud-sql-proxy https://storage.googleapis.com/cloud-sql-connectors/cloud-sql-proxy/v2.8.0/cloud-sql-proxy.linux.amd64
    chmod +x cloud-sql-proxy
    sudo mv cloud-sql-proxy /usr/local/bin/
fi

# Start Proxy in background
echo "🚀 Starting Proxy for $INSTANCE_CONNECTION_NAME..."
# Using port 5433 to avoid conflict with local Postgres (5432)
cloud-sql-proxy $INSTANCE_CONNECTION_NAME --port 5433 > proxy.log 2>&1 &
PROXY_PID=$!

echo "⏳ Waiting for proxy to be ready..."
sleep 5

echo "🛠 Applying migrations to Cloud SQL..."
# Read password securely
read -s -p "Enter DB Password for '$DB_USER': " DB_PASSWORD
echo ""

# Use PGPASSWORD for non-interactive login
export PGPASSWORD=$DB_PASSWORD

# Check if psql is installed
if ! command -v psql &> /dev/null; then
    echo "❌ 'psql' client not found. Please install postgresql-client."
    echo "Debian/Ubuntu: sudo apt-get install postgresql-client"
    kill $PROXY_PID
    exit 1
fi

# Run Migration
psql -h 127.0.0.1 -p 5433 -U $DB_USER -d $DB_NAME -f migrations/001_initial_schema.sql

echo "✅ Migration applied successfully!"

echo "🧹 Cleaning up proxy..."
kill $PROXY_PID
