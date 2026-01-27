#!/bin/sh
set -e

echo "Waiting for postgres..."

MAX_RETRIES=30
RETRY_COUNT=0

until PGPASSWORD=$POSTGRES_PASSWORD psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c '\q' >/dev/null 2>&1; do
  RETRY_COUNT=$((RETRY_COUNT + 1))

  if [ $RETRY_COUNT -ge $MAX_RETRIES ]; then
    echo "ERROR: Could not connect to postgres after $MAX_RETRIES attempts"
    exit 1
  fi

  echo "Postgres is unavailable (attempt $RETRY_COUNT/$MAX_RETRIES) - sleeping"
  sleep 2
done

echo "Postgres is up - checking migrations..."

# Проверяем наличие файлов миграций
if [ ! -d "/app/migrations" ] || [ -z "$(ls -A /app/migrations 2>/dev/null)" ]; then
  echo "No migration files found, skipping migrations"
else
  # Проверяем статус миграций
  set +e
  MIGRATION_STATUS=$(goose -dir /app/migrations postgres "host=$POSTGRES_HOST port=$POSTGRES_PORT user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$POSTGRES_DB sslmode=disable" status 2>&1)
  GOOSE_EXIT_CODE=$?
  set -e

  # Если есть pending миграции
  if echo "$MIGRATION_STATUS" | grep -qi "pending"; then
    echo "Running migrations..."
    goose -dir /app/migrations postgres "host=$POSTGRES_HOST port=$POSTGRES_PORT user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$POSTGRES_DB sslmode=disable" up
    echo "Migrations completed"
  else
    echo "All migrations are already applied"
  fi
fi

echo "Starting application..."
exec "$@"