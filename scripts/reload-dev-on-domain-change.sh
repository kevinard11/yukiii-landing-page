#!/bin/sh
set -eu

service=$1
desired=$2
case "$service" in
  backend)
    label=Backend
    port=8080
    marker=backend-server
    ;;
  frontend)
    label=Frontend
    port=5173
    marker=vite
    ;;
  *) exit 2 ;;
esac

pid_file="$service/tmp/$service.pid"
stamp="$service/tmp/edge-domains"
[ -s "$pid_file" ] || exit 0
pid=$(cat "$pid_file")
case "$pid" in ''|*[!0-9]*) exit 1 ;; esac
# Elakkan reload berulang jika proses yang sama sudah memakai daftar domain tersebut.
[ "$(cat "$stamp" 2>/dev/null || true)" != "$pid:$desired" ] || exit 0
if ! kill -0 "$pid" 2>/dev/null && ! lsof -a -p "$pid" >/dev/null 2>&1; then
  exit 0
fi
printf '%s: memuat ulang daftar domain yang diizinkan.\n' "$label"
sh scripts/stop-local-service.sh "$label" "$service" "$port" "$pid_file" "$marker"
