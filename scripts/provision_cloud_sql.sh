#!/bin/bash
set -e # Stop script on error

# Configuration
INSTANCE_NAME="swifttick-db-primary"
REGION="asia-southeast2" # Jakarta (Low Latency for ID)
TIER="db-custom-2-7680" # 2 vCPU, 7.5 GB RAM. (Penting untuk concurrency!)
DB_VERSION="POSTGRES_15"
DB_NAME="swifttick"
DB_USER="swifttick"

# Password prompt - Jangan hardcode password di script!
read -s -p "Enter password for DB User 'swifttick': " DB_PASSWORD
echo ""

echo "🚀 Starting Best Practice Cloud SQL Provisioning..."

# 1. Create Instance with Production Flags
# DDIA Ch. 3 (Storage): SSD is mandatory for IOPS
# DDIA Ch. 1 (Observability): Enabling logging flags
# Cost-Efficiency: Availability Type = ZONAL (Not HA) for learning. 
#                  Untuk Real Production, ganti ke REGIONAL (+$$$)
# FIX: deadlock_timeout expects milliseconds as integer (1000 not 1s)
gcloud sql instances create $INSTANCE_NAME \
    --project=$GOOGLE_CLOUD_PROJECT \
    --region=$REGION \
    --database-version=$DB_VERSION \
    --tier=$TIER \
    --storage-type=SSD \
    --storage-size=10GB \
    --storage-auto-increase \
    --availability-type=ZONAL \
    --database-flags=log_checkpoints=on,log_lock_waits=on,log_temp_files=0,log_min_duration_statement=1000,deadlock_timeout=1000 \
    --backup-start-time=02:00 \
    --retained-backups-count=7 \
    --enable-google-private-path # Persiapan untuk Private IP (opsional jika mau public access via proxy)

echo "✅ Instance creating... (this takes ~5-10 mins)"

# 2. Create Database
gcloud sql databases create $DB_NAME --instance=$INSTANCE_NAME

# 3. Create User
gcloud sql users create $DB_USER \
    --instance=$INSTANCE_NAME \
    --password=$DB_PASSWORD

echo "🎉 Database Ready!"
echo "Connection Name: $(gcloud sql instances describe $INSTANCE_NAME --format='value(connectionName)')"
echo ""
echo "📝 Observability Best Practices Enabled:"
echo "- log_lock_waits=on:  Mendeteksi Pessimistic Locking contention (DDIA Ch. 7)"
echo "- log_temp_files=0:   Mendeteksi query yang tumpah ke disk (Hash Join/Sort) - Performance Killer"
echo "- deadlock_timeout=1s: Fail fast saat deadlock terjadi"
