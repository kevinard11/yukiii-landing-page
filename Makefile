.PHONY: up down stop build rebuild logs ps restart clean dev dev-backend dev-frontend dev-postgres dev-postgres-start dev-postgres-ensure dev-postgres-stop dev-postgres-reload dev-postgres-logs dev-stop dev-logs dev-app-logs backend-start backend-stop backend-reload backend-logs frontend-start frontend-stop frontend-logs git-status git-push git-commit-push

# Docker commands return to the prompt; use logs to follow output.
up:
	docker compose up --build -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure
	docker compose up --build -d backend frontend

down:
	docker compose down

stop: down

build:
	docker compose build

rebuild:
	docker compose build --no-cache

logs:
	docker compose logs -f

ps:
	docker compose ps

restart:
	docker compose restart

clean:
	docker compose down --rmi local --volumes --remove-orphans

# Local development without Docker. Services run in the background.
JWT_SECRET ?= kevinside-local-dev-jwt-secret-change-before-production

dev:
	$(MAKE) dev-postgres-start
	$(MAKE) backend-start
	$(MAKE) frontend-start

dev-backend:
	$(MAKE) backend-start

dev-frontend:
	$(MAKE) frontend-start

dev-postgres: dev-postgres-start

dev-postgres-start:
	# Recreate to pick up bind-mount changes (for example /docker-bootstrap).
	docker compose up -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure

dev-postgres-ensure:
	@attempt=0; until docker compose exec -T postgres pg_isready -d postgres >/dev/null 2>&1; do attempt=$$((attempt + 1)); if [ $$attempt -ge 60 ]; then echo "PostgreSQL belum siap setelah 60 detik."; exit 1; fi; sleep 1; done
	docker compose exec -T postgres sh /docker-bootstrap/ensure-db.sh

dev-postgres-stop:
	docker compose stop postgres

dev-postgres-reload:
	docker compose up -d --force-recreate postgres
	$(MAKE) dev-postgres-ensure

dev-postgres-logs:
	docker compose logs -f postgres

dev-stop:
	$(MAKE) frontend-stop
	$(MAKE) backend-stop
	$(MAKE) dev-postgres-stop

dev-logs:
	$(MAKE) --jobs=2 dev-app-logs dev-postgres-logs

dev-app-logs:
	tail -f backend/tmp/backend.log frontend/tmp/frontend.log

backend-start:
	@if [ -f backend/tmp/backend.pid ] && kill -0 "$$(cat backend/tmp/backend.pid)" 2>/dev/null; then echo "Backend sudah berjalan (PID $$(cat backend/tmp/backend.pid))."; else cd backend && mkdir -p tmp && go build -o tmp/backend-server . && (nohup env JWT_SECRET="$(JWT_SECRET)" ./tmp/backend-server >tmp/backend.log 2>&1 </dev/null & echo $$! >tmp/backend.pid) && echo "Backend berjalan di background. Log: backend/tmp/backend.log"; fi

backend-stop:
	@if [ -f backend/tmp/backend.pid ]; then pid=$$(cat backend/tmp/backend.pid); kill "$$pid" 2>/dev/null || true; rm -f backend/tmp/backend.pid; echo "Backend dihentikan."; else echo "PID backend tidak ditemukan; backend mungkin tidak berjalan."; fi

backend-reload:
	$(MAKE) backend-stop
	$(MAKE) backend-start

backend-logs:
	tail -f backend/tmp/backend.log

frontend-start:
	@if [ -f frontend/tmp/frontend.pid ] && kill -0 "$$(cat frontend/tmp/frontend.pid)" 2>/dev/null; then echo "Frontend sudah berjalan (PID $$(cat frontend/tmp/frontend.pid))."; else cd frontend && if [ ! -x node_modules/.bin/vite ]; then npm install; fi && mkdir -p tmp && (nohup ./node_modules/.bin/vite --host 0.0.0.0 >tmp/frontend.log 2>&1 </dev/null & echo $$! >tmp/frontend.pid) && echo "Frontend berjalan di background. Log: frontend/tmp/frontend.log"; fi

frontend-stop:
	@if [ -f frontend/tmp/frontend.pid ]; then pid=$$(cat frontend/tmp/frontend.pid); kill "$$pid" 2>/dev/null || true; rm -f frontend/tmp/frontend.pid; echo "Frontend dihentikan."; else echo "PID frontend tidak ditemukan; frontend mungkin tidak berjalan."; fi

frontend-logs:
	tail -f frontend/tmp/frontend.log

git-status:
	git status --short --branch

git-push:
	@branch=$$(git branch --show-current); \
	if [ -z "$$branch" ]; then echo "Tidak bisa push: HEAD tidak berada di branch."; exit 1; fi; \
	if git rev-parse --abbrev-ref --symbolic-full-name '@{upstream}' >/dev/null 2>&1; then \
		git push; \
	else \
		git push --set-upstream origin "$$branch"; \
	fi

git-commit-push:
	@if [ -z "$(MESSAGE)" ]; then echo 'Gunakan: make git-commit-push MESSAGE="pesan commit Anda"'; exit 2; fi
	git add -A
	git reset --quiet HEAD -- .DS_Store ':(glob)**/.DS_Store' backend/tmp frontend/tmp
	git commit -m "$(MESSAGE)"
	$(MAKE) git-push
