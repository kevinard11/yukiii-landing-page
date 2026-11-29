.PHONY: up down stop build rebuild logs ps restart clean wazuh-network dev dev-backend dev-frontend dev-postgres dev-postgres-start dev-postgres-ensure dev-postgres-stop dev-postgres-reload dev-postgres-logs dev-pgadmin dev-pgadmin-stop dev-pgadmin-logs dev-stop dev-logs dev-app-logs backend-start backend-stop backend-reload backend-logs frontend-start frontend-stop frontend-logs api-docs git-status git-push git-commit-push

APP_ENV ?= development
LOG_NETWORK_NAME ?= $(shell sed -n 's/^LOG_NETWORK_NAME=//p' .env 2>/dev/null | tail -1)
LOG_NETWORK_SUBNET ?= $(shell sed -n 's/^LOG_NETWORK_SUBNET=//p' .env 2>/dev/null | tail -1)
LOG_NETWORK_NAME := $(if $(strip $(LOG_NETWORK_NAME)),$(LOG_NETWORK_NAME),yukiii-logs)
LOG_NETWORK_SUBNET := $(if $(strip $(LOG_NETWORK_SUBNET)),$(LOG_NETWORK_SUBNET),172.20.20.0/24)

# Docker commands return to the prompt; use logs to follow output.
up: wazuh-network
	docker compose up --build -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure
	@if [ "$(APP_ENV)" = "production" ]; then \
		docker compose up --build -d backend frontend; \
	else \
		docker compose --profile dev up --build -d backend frontend pgadmin; \
	fi

# The external network remains available when the separate Wazuh stack is stopped.
wazuh-network:
	@if docker network inspect "$(LOG_NETWORK_NAME)" >/dev/null 2>&1; then \
		actual_subnet=$$(docker network inspect "$(LOG_NETWORK_NAME)" --format '{{range .IPAM.Config}}{{.Subnet}}{{end}}' | tr -d '[:space:]'); \
		if [ "$$actual_subnet" != "$(LOG_NETWORK_SUBNET)" ]; then echo "Network $(LOG_NETWORK_NAME) memakai subnet $$actual_subnet; yang diharapkan $(LOG_NETWORK_SUBNET)." >&2; exit 1; fi; \
		echo "Network Docker $(LOG_NETWORK_NAME) tersedia ($$actual_subnet)."; \
	else docker network create --driver bridge --subnet "$(LOG_NETWORK_SUBNET)" "$(LOG_NETWORK_NAME)"; fi

# Menghentikan dan menghapus container stack Compose.
down:
	docker compose down

# Alias untuk menghentikan stack Compose.
stop: down

# Membangun image seluruh service tanpa menjalankannya.
build:
	docker compose build

# Membangun ulang image seluruh service tanpa cache build.
rebuild:
	docker compose build --no-cache

# Mengikuti log container dari seluruh service.
logs:
	docker compose logs -f

# Menampilkan status container dalam stack Compose.
ps:
	docker compose ps

# Merestart container service yang sedang berjalan.
restart:
	docker compose restart

# Menghapus container, image lokal, volume, dan orphan stack Compose.
clean:
	docker compose down --rmi local --volumes --remove-orphans

# Local development without Docker. Services run in the background.
JWT_SECRET ?= kevinside-local-dev-jwt-secret-change-before-production
MINIO_BUCKET ?= kevinside
MINIO_USE_SSL ?= false
# Backend lokal mengakses port probe Wazuh yang dipublikasikan ke host.
WAZUH_LOCAL_HEALTHCHECK_ADDRESS ?= 127.0.0.1:55000
export MINIO_ENDPOINT MINIO_ACCESS_KEY MINIO_SECRET_KEY MINIO_BUCKET MINIO_USE_SSL

# Menjalankan service development lokal tanpa container aplikasi.
dev:
	$(MAKE) dev-postgres-start
	$(MAKE) dev-pgadmin
	$(MAKE) backend-start
	$(MAKE) frontend-start

# Menjalankan backend lokal untuk development.
dev-backend:
	$(MAKE) backend-start

# Menjalankan frontend lokal untuk development.
dev-frontend:
	$(MAKE) frontend-start

# Menyalakan PostgreSQL development beserta skrip database.
dev-postgres: dev-postgres-start

# Menyalakan PostgreSQL dan memastikan skrip database diterapkan.
dev-postgres-start:
	# Recreate to pick up bind-mount changes (for example /docker-bootstrap).
	docker compose up -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure

# Menunggu PostgreSQL siap lalu menjalankan bootstrap database.
dev-postgres-ensure:
	@attempt=0; until docker compose exec -T postgres pg_isready -d postgres >/dev/null 2>&1; do attempt=$$((attempt + 1)); if [ $$attempt -ge 60 ]; then echo "PostgreSQL belum siap setelah 60 detik."; exit 1; fi; sleep 1; done
	docker compose exec -T postgres sh /docker-bootstrap/ensure-db.sh

# Menghentikan container PostgreSQL development.
dev-postgres-stop:
	docker compose stop postgres

# Membuat ulang container PostgreSQL agar konfigurasi terbaru diterapkan.
dev-postgres-reload:
	docker compose up -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure

# Mengikuti log PostgreSQL.
dev-postgres-logs:
	docker compose logs -f postgres

# pgAdmin is available at http://localhost:5050 in the development profile.
dev-pgadmin:
	docker compose --profile dev up -d pgadmin

# Menghentikan container pgAdmin.
dev-pgadmin-stop:
	docker compose --profile dev stop pgadmin

# Mengikuti log pgAdmin.
dev-pgadmin-logs:
	docker compose logs -f pgadmin

# Membangkitkan ulang dokumen Swagger dari anotasi API Go.
api-docs:
	cd backend && go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -o docs --parseInternal

# Menghentikan service lokal dan seluruh container development.
dev-stop:
	@status=0; \
	$(MAKE) frontend-stop || status=1; \
	$(MAKE) backend-stop || status=1; \
	$(MAKE) dev-pgadmin-stop || status=1; \
	docker compose stop || status=1; \
	exit $$status

# Mengikuti log aplikasi lokal dan PostgreSQL secara bersamaan.
dev-logs:
	$(MAKE) --jobs=2 dev-app-logs dev-postgres-logs

# Mengikuti log backend dan frontend yang berjalan lokal.
dev-app-logs:
	tail -f backend/tmp/backend.log frontend/tmp/frontend.log

# Membangun lalu menjalankan backend lokal di background.
backend-start:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	if [ -f backend/tmp/backend.pid ] && kill -0 "$$(cat backend/tmp/backend.pid)" 2>/dev/null; then echo "Backend sudah berjalan (PID $$(cat backend/tmp/backend.pid))."; else cd backend && mkdir -p tmp && go build -o tmp/backend-server . && (nohup env JWT_SECRET="$(JWT_SECRET)" APP_ENV="$(APP_ENV)" AUTH_COOKIE_NAME="$${AUTH_COOKIE_NAME:-kevinside_session}" AUTH_COOKIE_SECURE="$${AUTH_COOKIE_SECURE:-}" AUTH_COOKIE_SAME_SITE="$${AUTH_COOKIE_SAME_SITE:-lax}" AUTH_ALLOWED_ORIGINS="$${AUTH_ALLOWED_ORIGINS:-}" SWAGGER_ENABLED="$(SWAGGER_ENABLED)" WAZUH_SYSLOG_ENABLED=false WAZUH_HEALTHCHECK_ADDRESS="$(WAZUH_LOCAL_HEALTHCHECK_ADDRESS)" ./tmp/backend-server >tmp/backend.log 2>&1 </dev/null & echo $$! >tmp/backend.pid) && echo "Backend berjalan di background. Log: backend/tmp/backend.log"; fi

# Menghentikan backend lokal milik project ini.
backend-stop:
	sh scripts/stop-local-service.sh Backend backend 8080 backend/tmp/backend.pid backend-server

# Menghentikan lalu membangun dan menjalankan ulang backend.
backend-reload:
	$(MAKE) backend-stop
	$(MAKE) backend-start

# Mengikuti log backend lokal.
backend-logs:
	tail -f backend/tmp/backend.log

# Memasang dependency bila perlu lalu menjalankan frontend di background.
frontend-start:
	@if [ -f frontend/tmp/frontend.pid ] && kill -0 "$$(cat frontend/tmp/frontend.pid)" 2>/dev/null; then echo "Frontend sudah berjalan (PID $$(cat frontend/tmp/frontend.pid))."; else cd frontend && if [ ! -x node_modules/.bin/vite ]; then npm install; fi && mkdir -p tmp && (nohup ./node_modules/.bin/vite --host 0.0.0.0 >tmp/frontend.log 2>&1 </dev/null & echo $$! >tmp/frontend.pid) && echo "Frontend berjalan di background. Log: frontend/tmp/frontend.log"; fi

# Menghentikan frontend lokal milik project ini.
frontend-stop:
	sh scripts/stop-local-service.sh Frontend frontend 5173 frontend/tmp/frontend.pid vite

# Mengikuti log frontend lokal.
frontend-logs:
	tail -f frontend/tmp/frontend.log

# Menampilkan branch dan perubahan Git saat ini.
git-status:
	git status --short --branch

# Mendorong commit branch aktif ke remote Git.
git-push:
	@branch=$$(git branch --show-current); \
	if [ -z "$$branch" ]; then echo "Tidak bisa push: HEAD tidak berada di branch."; exit 1; fi; \
	if git rev-parse --abbrev-ref --symbolic-full-name '@{upstream}' >/dev/null 2>&1; then \
		git push; \
	else \
		git push --set-upstream origin "$$branch"; \
	fi

# Membuat commit dengan MESSAGE lalu mendorongnya ke remote.
git-commit-push:
	@if [ -z "$(MESSAGE)" ]; then echo 'Gunakan: make git-commit-push MESSAGE="pesan commit Anda"'; exit 2; fi
	git add -A
	git reset --quiet HEAD -- .DS_Store ':(glob)**/.DS_Store' backend/tmp frontend/tmp
	git commit -m "$(MESSAGE)"
	$(MAKE) git-push
