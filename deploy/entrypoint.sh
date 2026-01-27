#!/bin/sh
set -e

echo "Waiting for postgres..."

MAX_RETRIES=30
RETRY_COUNT=0

until PGPASSWORD=$POSTGRES_PASSWORD psql -h "$POSTGRES_HOST" -p $POSTGRES_PORT -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c '\q' 2>&1; do
  RETRY_COUNT=$((RETRY_COUNT + 1))

  if [ $RETRY_COUNT -ge $MAX_RETRIES ]; then
    echo "ERROR: Could not connect to postgres after $MAX_RETRIES attempts"
    echo "Trying to ping host: $POSTGRES_HOST"
    ping -c 2 "$POSTGRES_HOST" || echo "Cannot ping postgres host"
    exit 1
  fi

  echo "Postgres is unavailable (attempt $RETRY_COUNT/$MAX_RETRIES) - sleeping"
  sleep 2
done

echo "Postgres is up - checking migration status..."

# Проверяем статус миграций
MIGRATION_STATUS=$(goose -dir /app/migrations postgres "host=$POSTGRES_HOST port=$POSTGRES_PORT user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$POSTGRES_DB sslmode=disable" status 2>&1 || echo "")

# Проверяем, есть ли pending миграции
if echo "$MIGRATION_STATUS" | grep -q "Pending" || echo "$MIGRATION_STATUS" | grep -q "no migration"; then
  echo "Found pending migrations, running goose up..."
  goose -dir /app/migrations postgres "host=$POSTGRES_HOST port=$POSTGRES_PORT user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$POSTGRES_DB sslmode=disable" up
  echo "Migrations completed"
else
  echo "All migrations are already applied, skipping..."
fi

echo "Starting application..."
exec "$@"