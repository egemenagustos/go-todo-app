#!/usr/bin/env bash
set -e

CONTAINER_NAME="todo-postgres"
POSTGRES_USER="postgres"
POSTGRES_PASSWORD="postgres"
POSTGRES_DB="todo_app"
HOST_PORT="6433"

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
  echo "Starting existing PostgreSQL container..."
  docker start "${CONTAINER_NAME}"
else
  echo "Creating PostgreSQL container..."

  docker run \
    --name "${CONTAINER_NAME}" \
    -e POSTGRES_USER="${POSTGRES_USER}" \
    -e POSTGRES_PASSWORD="${POSTGRES_PASSWORD}" \
    -e POSTGRES_DB="${POSTGRES_DB}" \
    -p "${HOST_PORT}:5432" \
    -d postgres:16
fi

echo "Waiting for PostgreSQL..."

until docker exec "${CONTAINER_NAME}" \
  pg_isready -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" > /dev/null 2>&1; do
  sleep 1
done

echo "Creating todos table..."

docker exec -i "${CONTAINER_NAME}" \
  psql \
  -U "${POSTGRES_USER}" \
  -d "${POSTGRES_DB}" <<'SQL'
CREATE TABLE IF NOT EXISTS todos (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT FALSE
);

TRUNCATE TABLE todos RESTART IDENTITY;

INSERT INTO todos (title, completed)
VALUES
    ('Learn Go', TRUE),
    ('Build Todo API', FALSE),
    ('Add PostgreSQL repository', FALSE);
SQL

echo "PostgreSQL is ready on localhost:${HOST_PORT}"