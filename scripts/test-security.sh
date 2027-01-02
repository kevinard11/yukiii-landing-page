#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
temp_dir=$(mktemp -d)
container=''
exam_container=''
minio_container=''
backend_pid=''
frontend_pids=''
cleanup() {
    for pid in $frontend_pids; do kill "$pid" 2>/dev/null || true; done
    if [ -n "$backend_pid" ]; then kill "$backend_pid" 2>/dev/null || true; fi
    if [ -n "$exam_container" ]; then docker rm -fv "$exam_container" >/dev/null 2>&1 || true; fi
    if [ -n "$container" ]; then docker rm -fv "$container" >/dev/null 2>&1 || true; fi
    if [ -n "$minio_container" ]; then docker rm -fv "$minio_container" >/dev/null 2>&1 || true; fi
    rm -rf "$temp_dir"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Docker memilih port kosong dan bind hanya ke loopback. Kredensial hanya dipakai oleh proses pengujian.
db_password=$(openssl rand -hex 24)
jwt_secret=$(openssl rand -hex 32)
totp_key=$(openssl rand -hex 32)
container=$(docker run --detach --publish 127.0.0.1::5432 \
    -e POSTGRES_USER=kevinside -e POSTGRES_DB=kevinside -e POSTGRES_PASSWORD="$db_password" \
    --mount "type=bind,source=$root/database,target=/docker-bootstrap,readonly" postgres:18-alpine)
attempt=0
until docker exec "$container" pg_isready -h 127.0.0.1 -U kevinside >/dev/null 2>&1; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 30 ]; then docker logs "$container"; exit 1; fi
    sleep 1
done

docker exec "$container" sh /docker-bootstrap/ensure-db.sh >"$temp_dir/migration.log" 2>&1 || { cat "$temp_dir/migration.log"; exit 1; }
docker exec "$container" sh /docker-bootstrap/ensure-db.sh >"$temp_dir/rerun.log" 2>&1 || { cat "$temp_dir/rerun.log"; exit 1; }
grep -q 'Sudah diterapkan: 040_dashboard_calendar.sql' "$temp_dir/rerun.log"
# Pastikan semua panduan muncul sekali untuk admin.
guides=$(docker exec -i "$container" psql -XAt -v ON_ERROR_STOP=1 -U kevinside -d kevinside <<'SQL'
SELECT count(*) FROM (
    SELECT p.title
    FROM public.pages p
    JOIN public."user" u ON u.user_id = p.user_id
    WHERE u.username = 'admin' AND NOT p.is_deleted
      AND p.title IN ('Panduan Sesi, CSRF, dan Keamanan KevInside', 'Catatan Implementasi Keamanan KevInside', 'Panduan Kalender KevInside', 'Ujian Soal · Panduan admin dan peserta', 'Dashboard dan pencarian · Saat data tidak muncul di DEV',
        'Itinerary · Fungsi, kode dan deployment',
        'Draft Dokumen · Fungsi, kode dan deployment',
        'Watermark TTE · Fungsi, kode dan deployment',
        'Resolusi · Fungsi, kode dan deployment')
      AND jsonb_array_length(p.content->'blocks') >= 7
    GROUP BY p.title HAVING count(*) = 1
) AS guides;
SQL
)
test "$guides" = "9"
echo 'Migrasi, checksum ulang, dan seed panduan admin lulus.'

# Jalankan MinIO terisolasi jika image yang dipilih tersedia di Docker lokal.
minio_endpoint=''
minio_access=''
minio_secret=''
minio_image=${SECURITY_MINIO_IMAGE:-yukiii-minio:local}
if docker image inspect "$minio_image" >/dev/null 2>&1; then
    minio_access="test$(openssl rand -hex 8)"
    minio_secret=$(openssl rand -hex 24)
    minio_container=$(docker run --detach --publish 127.0.0.1::9000 \
        -e MINIO_ROOT_USER="$minio_access" -e MINIO_ROOT_PASSWORD="$minio_secret" \
        "$minio_image" server /data)
    minio_endpoint=$(docker port "$minio_container" 9000/tcp)
    attempt=0
    until curl -fsS "http://$minio_endpoint/minio/health/ready" >/dev/null 2>&1; do
        attempt=$((attempt + 1))
        if [ "$attempt" -ge 30 ]; then docker logs "$minio_container"; exit 1; fi
        sleep 1
    done
    (cd "$root/backend" && GOWORK=off SECURITY_MINIO_ENDPOINT="$minio_endpoint" \
        SECURITY_MINIO_ACCESS_KEY="$minio_access" SECURITY_MINIO_SECRET_KEY="$minio_secret" \
        go test ./internal/storage/minio -run '^TestSecurityMinIOBucket$' -count=1)
else
    echo "Uji MinIO dilewati karena image $minio_image belum tersedia."
fi

# Integrasi lintas repo bersifat opsional untuk runner yang memiliki image privat.
export EXAMS_URL=
if [ "${TEST_UJIAN:-0}" = 1 ]; then
    image=${UJIAN_IMAGE:-yukiii-ujian:local}
    host=$(docker inspect -f '{{.NetworkSettings.Networks.bridge.IPAddress}}' "$container")
    target_password=$(openssl rand -hex 32)
    export PGHOST="$host" PGUSER=ujian_soal PGDATABASE=ujian_soal PGPASSWORD="$target_password"
    for attempt in 1 2; do
        docker run --rm -e PGHOST -e PGUSER -e PGDATABASE -e PGPASSWORD -e LOCAL_CLUSTER=1 \
            -e SOURCE_PASSWORD="$db_password" "$image" python -m portal.migrate
    done
    exam_container=$(docker run -d -p 127.0.0.1::8016 -e PGHOST -e PGUSER -e PGDATABASE -e PGPASSWORD "$image")
    exam_address=$(docker port "$exam_container" 8016/tcp)
    export EXAMS_URL="http://$exam_address"
    curl -fsS --retry 15 --retry-all-errors --retry-delay 1 "$EXAMS_URL/health" >/dev/null
fi
db_address=$(docker port "$container" 5432/tcp)
# Tahan tiga socket sekaligus selama pemilihan port agar hasilnya berbeda.
set -- $(python3 -c 'import socket; sockets = [socket.socket() for _ in range(3)]; [s.bind(("127.0.0.1", 0)) for s in sockets]; print(*(s.getsockname()[1] for s in sockets))')
backend_port=$1
dev_port=$2
preview_port=$3
origin="http://localhost:$backend_port"
(cd "$root/backend" && GOWORK=off go build -o "$temp_dir/backend" .)
env APP_ENV=development DEV_TOKENS_ENABLED=true JWT_SECRET="$jwt_secret" TOTP_ENCRYPTION_KEY="$totp_key" AUTH_ALLOWED_ORIGINS="$origin,http://localhost:$dev_port,http://localhost:$preview_port" \
    AUTH_COOKIE_SECURE=false AUTH_LOCAL_HTTP_ORIGINS= MINIO_ENDPOINT="$minio_endpoint" MINIO_PUBLIC_ENDPOINT= MINIO_USE_SSL=false \
    MINIO_ACCESS_KEY="$minio_access" MINIO_SECRET_KEY="$minio_secret" MINIO_BUCKET=kevinside-security WAZUH_SYSLOG_ENABLED=false \
    DB_NAME=kevinside DB_USER=kevinside DB_HOST=127.0.0.1 DB_PORT="${db_address##*:}" DB_PASSWORD="$db_password" BACKEND_PORT="$backend_port" \
    "$temp_dir/backend" >"$temp_dir/backend.log" 2>&1 &
backend_pid=$!
# Jalankan dua jalur Vite dengan konfigurasi proyek, tanpa memakai cache atau dist lokal.
(cd "$root/frontend" && npm run build -- --outDir "$temp_dir/site" --emptyOutDir) >"$temp_dir/build.log" 2>&1 || { cat "$temp_dir/build.log"; exit 1; }
for mode in dev preview; do
    frontend_port=$dev_port
    if [ "$mode" = preview ]; then frontend_port=$preview_port; fi
    (
        cd "$root/frontend"
        exec env VITE_API_PROXY_TARGET="http://127.0.0.1:$backend_port" node --input-type=module -e '
            import { createServer, preview } from "vite";
            import project from "./vite.config.js";
            const [, mode, port, output, cache] = process.argv;
            const address = { host: "127.0.0.1", port: Number(port), strictPort: true };
            const options = {
                ...project, configFile: false, cacheDir: cache, build: { outDir: output },
                server: { ...project.server, ...address }, preview: address,
            };
            if (mode === "dev") await (await createServer(options)).listen();
            else await preview(options);
        ' "$mode" "$frontend_port" "$temp_dir/site" "$temp_dir/cache-$mode"
    ) >"$temp_dir/$mode.log" 2>&1 &
    frontend_pids="$frontend_pids $!"
done

if ! python3 "$root/scripts/test-security-api.py" "$origin" "$container" "$minio_container" "http://localhost:$dev_port" "http://localhost:$preview_port"; then
    tail -n 20 "$temp_dir/backend.log" "$temp_dir/dev.log" "$temp_dir/preview.log"
    exit 1
fi
