#!/bin/sh
set -eu

POSTGRES_USER=${POSTGRES_USER:-kevinside}
POSTGRES_DB=${POSTGRES_DB:-kevinside}

# Gagal sejak awal jika mount/ConfigMap kosong agar backend tidak memulai tanpa schema.
set -- /docker-bootstrap/[0-9][0-9][0-9]_*.sql
if [ ! -f /docker-bootstrap/schema_scripts.sql ] || [ ! -f "$1" ]; then
  echo 'Script migrasi tidak ditemukan di /docker-bootstrap.' >&2
  exit 1
fi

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

echo "Memastikan tabel riwayat script pada database $POSTGRES_DB..."
psql --set ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  --file /docker-bootstrap/schema_scripts.sql

echo "Memeriksa script database..."
for script_path in /docker-bootstrap/[0-9][0-9][0-9]_*.sql; do
  [ -f "$script_path" ] || continue
  script_name=${script_path##*/}
  case "$script_name" in
    *[!A-Za-z0-9_.-]*)
      echo "Nama script tidak valid: $script_name" >&2
      echo "Gunakan hanya huruf, angka, titik, underscore, dan tanda hubung." >&2
      exit 1
      ;;
  esac

  script_checksum=$(sha256sum "$script_path" | cut -d ' ' -f 1)
  applied_checksum=$(psql --set ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --tuples-only --no-align \
    --command="SELECT checksum FROM public.schema_scripts WHERE script_name = '$script_name'")

  if [ -n "$applied_checksum" ]; then
    if [ "$applied_checksum" != "$script_checksum" ]; then
      echo "Checksum script $script_name berubah sejak diterapkan." >&2
      echo "Periksa file, lalu hapus baris $script_name dari public.schema_scripts jika ingin menjalankannya ulang." >&2
      exit 1
    fi
    echo "Sudah diterapkan: $script_name"
    continue
  fi

  echo "Menerapkan $script_name..."
  psql --set ON_ERROR_STOP=1 --single-transaction \
    --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
    --file "$script_path" \
    --command="INSERT INTO public.schema_scripts (script_name, checksum) VALUES ('$script_name', '$script_checksum')"
done

echo "Semua script database sudah diterapkan."
