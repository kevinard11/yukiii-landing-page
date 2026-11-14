#!/bin/sh
set -eu

POSTGRES_USER=${POSTGRES_USER:-kevinside}
POSTGRES_DB=${POSTGRES_DB:-kevinside}

case "$POSTGRES_DB" in
  *[!a-zA-Z0-9_]*|'')
    echo "Nama database hanya boleh berisi huruf, angka, dan underscore." >&2
    exit 1
    ;;
esac

database_exists=$(psql --username "$POSTGRES_USER" --dbname postgres --tuples-only --no-align \
  --command="SELECT 1 FROM pg_database WHERE datname = '$POSTGRES_DB'")

if [ "$database_exists" != "1" ]; then
  echo "Membuat database $POSTGRES_DB..."
  createdb --username "$POSTGRES_USER" "$POSTGRES_DB"
fi

echo "Memastikan schema pada database $POSTGRES_DB..."
psql --set ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  --file /docker-bootstrap/001_users.sql
psql --set ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  --file /docker-bootstrap/002_seed_admin.sql
