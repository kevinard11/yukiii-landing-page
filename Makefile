.PHONY: up down stop build rebuild logs ps restart clean wazuh-network dev dev-backend dev-frontend dev-postgres dev-postgres-start dev-postgres-ensure dev-postgres-stop dev-postgres-reload dev-postgres-logs dev-pgadmin dev-pgadmin-stop dev-pgadmin-logs dev-stop dev-logs dev-app-logs backend-start backend-stop backend-reload backend-logs frontend-start frontend-stop frontend-logs api-docs git-status git-push git-commit-push

APP_ENV ?= development
UPDATE_HOSTS ?= 1
TRAEFIK_DIR ?= ../yukiii-traefic
TERRAFORM_DIR ?= ../yukiii-terraform
export EDGE_AUDIT_TOKEN_FILE := $(abspath $(TRAEFIK_DIR)/runtime/audit-proxy.token)
export EDGE_CA_FILE := $(abspath $(TRAEFIK_DIR)/runtime/pki/ca.crt)
# Semua target utama memakai gateway Traefik secara otomatis.
APP_COMPOSE = docker compose $(COMPOSE_ENV_ARGS) -f docker-compose.yml -f docker-compose.edge.yml

COMPOSE_ENV_FILE ?= .env
COMPOSE_ENV_ARGS := $(if $(wildcard $(COMPOSE_ENV_FILE)),--env-file "$(COMPOSE_ENV_FILE)",)
LOG_NETWORK_NAME ?= $(shell sed -n 's/^LOG_NETWORK_NAME=//p' .env 2>/dev/null | tail -1)
LOG_NETWORK_SUBNET ?= $(shell sed -n 's/^LOG_NETWORK_SUBNET=//p' .env 2>/dev/null | tail -1)
LOG_NETWORK_NAME := $(if $(strip $(LOG_NETWORK_NAME)),$(LOG_NETWORK_NAME),yukiii-logs)
LOG_NETWORK_SUBNET := $(if $(strip $(LOG_NETWORK_SUBNET)),$(LOG_NETWORK_SUBNET),172.20.20.0/24)

# Docker commands return to the prompt; use logs to follow output.
up: wazuh-network
	$(MAKE) -C "$(TRAEFIK_DIR)" local-up APP_MODE=compose
	@set -e; \
	if [ -z "$${TOTP_ENCRYPTION_KEY:-}" ]; then TOTP_ENCRYPTION_KEY=$$(docker compose $(COMPOSE_ENV_ARGS) config --environment | sed -n 's/^TOTP_ENCRYPTION_KEY=//p'); fi; \
	if [ -z "$${TOTP_ENCRYPTION_KEY:-}" ]; then TOTP_ENCRYPTION_KEY=$$(sh scripts/totp-local-key.sh .totp.key); fi; \
	export UJIAN_DB_PASSWORD=$$(sh scripts/totp-local-key.sh .ujian.key); \
	export TOTP_ENCRYPTION_KEY; \
	export EDGE_AUTH_ORIGINS=$$(python3 "$(TRAEFIK_DIR)/scripts/profiles.py" origins compose); \
	export TRAEFIK_HEALTHCHECK_URL="$${TRAEFIK_HEALTHCHECK_URL:-$${EDGE_AUTH_ORIGINS%%,*}/.well-known/kevinside/traefik}"; \
	export EDGE_VITE_HOSTS=$$(python3 "$(TRAEFIK_DIR)/scripts/profiles.py" vite-hosts compose); \
	if [ "$(APP_ENV)" = "production" ]; then \
		$(APP_COMPOSE) up --build --renew-anon-volumes -d backend frontend ujian; \
	else \
		$(APP_COMPOSE) --profile dev up --build --renew-anon-volumes -d backend frontend ujian pgadmin; \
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
	docker compose $(COMPOSE_ENV_ARGS) --profile dev down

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
	docker compose $(COMPOSE_ENV_ARGS) --profile dev down --rmi local --volumes --remove-orphans

# Local development without Docker. Services run in the background.
JWT_SECRET ?= kevinside-local-dev-jwt-secret-change-before-production
MINIO_BUCKET ?= kevinside
MINIO_USE_SSL ?= false
# Backend lokal mengakses port probe Wazuh yang dipublikasikan ke host.
WAZUH_LOCAL_HEALTHCHECK_ADDRESS ?= 127.0.0.1:55000

# Menjalankan service development lokal tanpa container aplikasi.
dev:
	$(MAKE) -C "$(TRAEFIK_DIR)" local-up APP_MODE=dev
	$(MAKE) dev-postgres-start
	@UJIAN_DB_PASSWORD=$$(sh scripts/totp-local-key.sh .ujian.key) docker compose $(COMPOSE_ENV_ARGS) -f docker-compose.yml -f docker-compose.ujian-dev.yml up --build -d --wait ujian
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
	docker compose $(COMPOSE_ENV_ARGS) up -d postgres
	$(MAKE) dev-postgres-ensure

# Menunggu PostgreSQL siap lalu menjalankan bootstrap database.
dev-postgres-ensure:
	@attempt=0; until docker compose $(COMPOSE_ENV_ARGS) exec -T postgres pg_isready -d postgres >/dev/null 2>&1; do attempt=$$((attempt + 1)); if [ $$attempt -ge 60 ]; then echo "PostgreSQL belum siap setelah 60 detik."; exit 1; fi; sleep 1; done
	docker compose $(COMPOSE_ENV_ARGS) exec -T postgres sh /docker-bootstrap/ensure-db.sh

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
	cd backend && GOWORK=off go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -o docs --parseInternal

# Menghentikan service lokal dan seluruh container development.
dev-stop:
	@status=0; \
	$(MAKE) frontend-stop || status=1; \
	$(MAKE) backend-stop || status=1; \
	docker compose $(COMPOSE_ENV_ARGS) --profile dev rm --stop --force ujian ujian-init migrations pgadmin postgres || status=1; \
	$(MAKE) -C "$(TRAEFIK_DIR)" down || status=1; \
	exit $$status

# Mengikuti log aplikasi lokal dan PostgreSQL secara bersamaan.
dev-logs:
	$(MAKE) --jobs=2 dev-app-logs dev-postgres-logs

# Mengikuti log backend dan frontend yang berjalan lokal.
dev-app-logs:
	tail -f backend/tmp/backend.log frontend/tmp/frontend.log

# Membangun lalu menjalankan backend lokal di background.
backend-start:
	@if [ -f "$(if $(VM_ENV_FILE),$(VM_ENV_FILE),.env)" ]; then set -a; . ./$(if $(VM_ENV_FILE),$(VM_ENV_FILE),.env); set +a; fi; \
	if [ -z "$${TOTP_ENCRYPTION_KEY:-}" ]; then TOTP_ENCRYPTION_KEY=$$(sh scripts/totp-local-key.sh .totp.key) || exit 1; fi; \
	export EXAMS_URL="http://127.0.0.1:8016"; export MINESWEEPER_URL="$${MINESWEEPER_URL:-http://127.0.0.1:8000}"; \
	export TOTP_ENCRYPTION_KEY TOTP_ISSUER="$${TOTP_ISSUER:-KevInside Local}"; \
	export MINIO_ENDPOINT=yukiii-minio.com:443 MINIO_PUBLIC_ENDPOINT=yukiii-minio.com:443 MINIO_USE_SSL=true; \
	origins=$$(python3 "$(TRAEFIK_DIR)/scripts/profiles.py" origins dev) || exit 1; \
	sh scripts/reload-dev-on-domain-change.sh backend "$$origins" || exit 1; \
	export AUTH_COOKIE_SECURE=true AUTH_ALLOWED_ORIGINS="$$origins" PASSWORD_RESET_URL=https://yukiii-kevinside.com/reset-password; \
	export AUTH_LOCAL_HTTP_ORIGINS=http://localhost:5173,http://127.0.0.1:5173; \
	export TRAEFIK_HEALTHCHECK_URL="$${TRAEFIK_HEALTHCHECK_URL:-$${origins%%,*}/.well-known/kevinside/traefik}"; \
	export TRAEFIK_HEALTHCHECK_DIAL_ADDRESS="$${TRAEFIK_HEALTHCHECK_DIAL_ADDRESS:-127.0.0.1:443}" TRAEFIK_HEALTHCHECK_CA_FILE="$${TRAEFIK_HEALTHCHECK_CA_FILE:-$(EDGE_CA_FILE)}"; \
	export EDGE_TLS_CA_FILE="$${EDGE_TLS_CA_FILE:-$(EDGE_CA_FILE)}"; \
	export WAZUH_HEALTHCHECK_URL=https://yukiii-wazuh.com/ WAZUH_SYSLOG_ADDRESS=127.0.0.1:514 WAZUH_SYSLOG_ENABLED=true; \
	if [ -s "$(EDGE_AUDIT_TOKEN_FILE)" ]; then export AUDIT_PROXY_TOKEN_FILE="$(EDGE_AUDIT_TOKEN_FILE)"; fi; \
	if [ -f backend/tmp/backend.pid ] && kill -0 "$$(cat backend/tmp/backend.pid)" 2>/dev/null; then echo "Backend sudah berjalan (PID $$(cat backend/tmp/backend.pid))."; else cd backend && mkdir -p tmp && GOWORK=off go build -o tmp/backend-server . && (nohup env JWT_SECRET="$(JWT_SECRET)" APP_ENV="$(APP_ENV)" AUTH_COOKIE_NAME="$${AUTH_COOKIE_NAME:-kevinside_dev_session}" AUTH_COOKIE_SECURE="$${AUTH_COOKIE_SECURE:-}" AUTH_COOKIE_SAME_SITE="$${AUTH_COOKIE_SAME_SITE:-lax}" AUTH_ALLOWED_ORIGINS="$${AUTH_ALLOWED_ORIGINS:-}" SWAGGER_ENABLED="$(SWAGGER_ENABLED)" WAZUH_SYSLOG_ENABLED="$${WAZUH_SYSLOG_ENABLED:-false}" WAZUH_HEALTHCHECK_ADDRESS="$${WAZUH_LOCAL_HEALTHCHECK_ADDRESS:-$(WAZUH_LOCAL_HEALTHCHECK_ADDRESS)}" ./tmp/backend-server >tmp/backend.log 2>&1 </dev/null & pid=$$!; echo "$$pid" >tmp/backend.pid && printf '%s:%s\n' "$$pid" "$$origins" >tmp/edge-domains) && echo "Backend berjalan di background. Log: backend/tmp/backend.log"; fi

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
	@hosts=$$(python3 "$(TRAEFIK_DIR)/scripts/profiles.py" vite-hosts dev) || exit 1; \
	sh scripts/reload-dev-on-domain-change.sh frontend "$$hosts" || exit 1; \
	if [ -f frontend/tmp/frontend.pid ] && kill -0 "$$(cat frontend/tmp/frontend.pid)" 2>/dev/null; then echo "Frontend sudah berjalan (PID $$(cat frontend/tmp/frontend.pid))."; else cd frontend && if [ ! -x node_modules/.bin/vite ]; then npm install; fi && mkdir -p tmp && (nohup env EDGE_VITE_HOSTS="$$hosts" ./node_modules/.bin/vite --host 0.0.0.0 --strictPort >tmp/frontend.log 2>&1 </dev/null & pid=$$!; echo "$$pid" >tmp/frontend.pid && printf '%s:%s\n' "$$pid" "$$hosts" >tmp/edge-domains) && echo "Frontend berjalan di background. Log: frontend/tmp/frontend.log"; fi

# Menghentikan frontend lokal milik project ini.
frontend-stop:
	sh scripts/stop-local-service.sh Frontend frontend 5173 frontend/tmp/frontend.pid vite

# Mengikuti log frontend lokal.
frontend-logs:
	tail -f frontend/tmp/frontend.log

# Menampilkan branch dan perubahan Git saat ini.
git-status:
	git status --short --branch

# Tinjau atau commit source KevInside di branch aktif tanpa akses remote.
.PHONY: commit-check commit
commit-check commit:
	@python3 scripts/local-commit.py $@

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

# Kubernetes lokal memakai context eksplisit agar tidak salah memilih cluster.
KUBE_CONTEXT ?=
K8S_OVERLAY ?= kubernetes/overlays/local
export K8S_SECRET_ENV_FILE ?= kubernetes/secret.local.env
KUBECTL_K8S = kubectl --context $(KUBE_CONTEXT)

.PHONY: k8s-check k8s-images k8s-apply k8s-status k8s-logs k8s-forward k8s-stop
k8s-check:
	@test -n "$(KUBE_CONTEXT)" || { echo 'Tentukan context, contoh: make k8s-status KUBE_CONTEXT=nama-context'; exit 1; }
	@$(KUBECTL_K8S) cluster-info >/dev/null

# Image dibangun di Docker saat ini; impor ke containerd K3s dilakukan terpisah.
k8s-images:
	docker build -t yukiii-ujian:local ../ujian-soal
	docker build --target k3s -t kevinside-backend:local ./backend
	docker build --target k3s -t kevinside-frontend:local ./frontend

# Database dan migrasi disiapkan sebelum aplikasi. Secret dibuat melalui README.
k8s-apply: k8s-check
	@test -f "$(K8S_SECRET_ENV_FILE)" || { echo 'Buat kubernetes/secret.local.env sesuai README.'; exit 1; }
	$(KUBECTL_K8S) apply -f kubernetes/base/namespace.yaml
	$(KUBECTL_K8S) -n kevinside create secret generic kevinside-secrets --from-env-file="$(K8S_SECRET_ENV_FILE)" --dry-run=client -o yaml | $(KUBECTL_K8S) apply -f -
	$(KUBECTL_K8S) -n kevinside apply -f kubernetes/base/postgres.yaml
	$(KUBECTL_K8S) -n kevinside rollout status statefulset/postgres --timeout=180s
	$(KUBECTL_K8S) -n kevinside create configmap kevinside-db-scripts --from-file=database --dry-run=client -o yaml | $(KUBECTL_K8S) apply -f -
	$(KUBECTL_K8S) -n kevinside delete job kevinside-migrate --ignore-not-found --wait=true
	$(KUBECTL_K8S) apply -k kubernetes/migration
	$(KUBECTL_K8S) -n kevinside wait --for=condition=complete job/kevinside-migrate --timeout=180s
	@set -e; if ! $(KUBECTL_K8S) -n kevinside get secret ujian-db >/dev/null 2>&1; then \
		secret=$$(mktemp); trap 'rm -f "$$secret"' EXIT; \
		openssl rand -hex 32 | tr -d '\n' > "$$secret"; test -s "$$secret"; \
		$(KUBECTL_K8S) -n kevinside create secret generic ujian-db --from-file=password="$$secret"; \
	fi
	$(KUBECTL_K8S) -n kevinside delete job ujian-init --ignore-not-found --wait=true
	$(KUBECTL_K8S) -n kevinside apply -f kubernetes/ujian-init.yaml
	$(KUBECTL_K8S) -n kevinside wait --for=condition=complete job/ujian-init --timeout=180s
	$(KUBECTL_K8S) apply -k $(K8S_OVERLAY)
	@if [ "$${EDGE_VM:-0}" != 1 ] && [ -f kubernetes/config.vm.env ]; then $(KUBECTL_K8S) -n kevinside create configmap kevinside-config --from-env-file=kubernetes/config.vm.env --dry-run=client -o yaml | $(KUBECTL_K8S) apply -f -; fi
	$(KUBECTL_K8S) -n kevinside rollout status deployment/ujian --timeout=240s
	$(KUBECTL_K8S) -n kevinside rollout status deployment/backend --timeout=240s
	$(KUBECTL_K8S) -n kevinside rollout status deployment/frontend --timeout=240s

k8s-status: k8s-check
	$(KUBECTL_K8S) -n kevinside get pods,services,statefulsets,deployments,jobs,pvc

k8s-logs: k8s-check
	$(KUBECTL_K8S) -n kevinside logs deployment/backend --tail=100 -f

# Port-forward berjalan di foreground; Ctrl+C menghentikan akses lokal.
k8s-forward: k8s-check
	$(KUBECTL_K8S) -n kevinside port-forward service/frontend 5174:5173

# Hentikan aplikasi; PVC database sengaja tetap tersedia untuk deployment berikutnya.
k8s-stop: k8s-check
	$(KUBECTL_K8S) -n kevinside scale deployment/frontend deployment/backend --replicas=0
	$(KUBECTL_K8S) -n kevinside scale statefulset/postgres --replicas=0

# Build, impor image ke Multipass, migrasi, dan deploy KevInside ke K3s lokal.
.PHONY: k8s-local-up k8s-local
k8s-local-up:
	sh scripts/k8s-local-up.sh

# Jalankan deployment dan port-forward di background agar terminal langsung kembali.
.PHONY: k8s-local-logs k8s-local-stop-forward k8s-local-stop
k8s-local:
	@mkdir -p backend/tmp; \
	pid_file=backend/tmp/k8s-local.pid; \
	if [ -f "$$pid_file" ]; then \
	  pid=$$(cat "$$pid_file"); \
	  if kill -0 "$$pid" 2>/dev/null; then echo "Proses K3s lokal sudah berjalan (PID $$pid). Lihat make k8s-local-logs."; exit 0; fi; \
	  rm -f "$$pid_file"; \
	fi; \
	if lsof -nP -iTCP:5174 -sTCP:LISTEN >/dev/null 2>&1; then \
	  echo 'Port 5174 sudah digunakan. Hentikan port-forward yang sedang berjalan terlebih dahulu.' >&2; exit 1; \
	fi; \
	nohup sh scripts/k8s-local-background.sh >backend/tmp/k8s-local.log 2>&1 </dev/null & \
	echo $$! > "$$pid_file"; \
	echo 'Deployment berjalan di background. Pantau dengan make k8s-local-logs.'; \
	if [ "$${EDGE_VM:-0}" = 1 ]; then \
		echo 'Setelah gateway siap, buka https://yukiii-kevinside.com.'; \
	else \
		echo 'Setelah siap, buka http://localhost:5174.'; \
	fi

# Melihat log deployment dan port-forward; Ctrl+C hanya menghentikan tampilan log.
k8s-local-logs:
	@mkdir -p backend/tmp
	@touch backend/tmp/k8s-local.log
	tail -f backend/tmp/k8s-local.log

# Menghentikan port-forward tanpa mematikan Pod.
k8s-local-stop-forward:
	sh scripts/k8s-local-stop-forward.sh

# Hentikan port-forward milik script lalu workload lokal; PVC dan VM tetap ada.
k8s-local-stop:
	$(MAKE) k8s-local-stop-forward
	@KUBECONFIG="$(if $(K8S_KUBECONFIG),$(K8S_KUBECONFIG),$(CURDIR)/kubernetes/kubeconfig.local.yaml)"; \
	context=$$(KUBECONFIG="$$KUBECONFIG" kubectl config current-context) || exit 1; \
	KUBECONFIG="$$KUBECONFIG" $(MAKE) k8s-stop KUBE_CONTEXT="$$context"

# Pilih overlay dua node dan import image ke server serta worker Multipass.
.PHONY: k8s-two-node k8s-two-nodes k8s-two-node-up
k8s-two-node-up: k8s-two-node-hosts
	EDGE_VM=1 K8S_OVERLAY=kubernetes/overlays/local-two-node K8S_NODE_NAMES="$${K8S_VM_NAME:-kevinside-k3s} $${K8S_WORKER_NAME:-kevinside-k3s-worker}" sh scripts/k8s-local-up.sh

# Siapkan domain di terminal sebelum proses latar agar sudo dapat meminta izin.
.PHONY: k8s-two-node-hosts
k8s-two-node-hosts:
	$(MAKE) -C "$(TERRAFORM_DIR)" k8s-vm-start \
		VM_NAME="$${K8S_VM_NAME:-kevinside-k3s}" WORKER_NAME="$${K8S_WORKER_NAME:-kevinside-k3s-worker}"
	@set -e; \
	vm="$${EDGE_VM_NAME:-yukiii-nginx}"; \
	multipass start "$$vm"; \
	ip=$$(sh "$(TERRAFORM_DIR)/scripts/vm-ip.sh" "$$vm"); \
	hosts_script="$(TRAEFIK_DIR)/scripts/hosts.sh"; \
	if [ "$(UPDATE_HOSTS)" = 1 ] && ! sh "$$hosts_script" --check "$$ip" k3s; then \
		echo "Arahkan domain ke VM proxy $$ip. Masukkan password admin Mac jika diminta."; \
		sudo sh "$$hosts_script" "$$ip" k3s; \
	fi

k8s-two-node: k8s-two-node-hosts
	@EDGE_VM=1 K8S_OVERLAY=kubernetes/overlays/local-two-node K8S_NODE_NAMES="$${K8S_VM_NAME:-kevinside-k3s} $${K8S_WORKER_NAME:-kevinside-k3s-worker}" $(MAKE) k8s-local

# Alias bentuk jamak agar command dua node mudah diingat.
k8s-two-nodes: k8s-two-node

# Menyiapkan konfigurasi lokal VM tanpa menyimpan credential di Git.
.PHONY: configure-vm-services dev-vm up-vm
configure-vm-services:
	python3 scripts/configure-vm-services.py

dev-vm:
	$(MAKE) dev VM_ENV_FILE=.env.vm

up-vm:
	$(MAKE) up COMPOSE_ENV_FILE=.env.vm

.PHONY: test-security
test-security:
	cd backend && GOWORK=off go test ./...
	cd frontend && npm test
	sh scripts/test-security.sh
