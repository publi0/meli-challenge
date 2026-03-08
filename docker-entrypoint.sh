#!/bin/sh
set -e

DB_PATH="${DB_PATH:-data/items.db}"

if [ ! -f "$DB_PATH" ]; then
    mkdir -p "$(dirname "$DB_PATH")"
    sqlite3 "$DB_PATH" < /app/db/schema.sql
    sqlite3 "$DB_PATH" < /app/db/seed.sql
fi

exec ./meli-desafio
