#!/bin/bash
set -e

# Configuration
PROJECT_ID="feisty-coder-478022-q8"
REGION="asia-southeast2"
SERVICE_NAME="swifttick"
INSTANCE_CONNECTION_NAME="feisty-coder-478022-q8:asia-southeast2:swifttick-db-primary"
DB_USER="swifttick"
DB_NAME="swifttick"

echo "🚀 Deploying SwiftTick to Cloud Run (Bypassing Local Setup)..."

# Ask for DB Password securely
read -s -p "Enter DB Password for '$DB_USER': " DB_PASSWORD
echo ""

# 1. Build & Push Container to Google Container Registry (GCR)
echo "📦 Building Container..."
gcloud builds submit --tag gcr.io/$PROJECT_ID/$SERVICE_NAME

# 2. Deploy to Cloud Run with SQL Connection
echo "☁️ Deploying to Cloud Run..."
gcloud run deploy $SERVICE_NAME \
  --image gcr.io/$PROJECT_ID/$SERVICE_NAME \
  --platform managed \
  --region $REGION \
  --allow-unauthenticated \
  --add-cloudsql-instances $INSTANCE_CONNECTION_NAME \
  --set-env-vars INSTANCE_CONNECTION_NAME=$INSTANCE_CONNECTION_NAME \
  --set-env-vars DB_USER=$DB_USER \
  --set-env-vars DB_PASS=$DB_PASSWORD \
  --set-env-vars DB_NAME=$DB_NAME \
  --set-env-vars DATABASE_URL="postgres://$DB_USER:$DB_PASSWORD@/$DB_NAME?host=/cloudsql/$INSTANCE_CONNECTION_NAME" \
  --set-env-vars LOCKING_STRATEGY=optimistic \
  --set-env-vars METRICS_ENABLED=true

echo "✅ Deployment Complete!"
echo "🌍 URL: $(gcloud run services describe $SERVICE_NAME --platform managed --region $REGION --format 'value(status.url)')"
