.PHONY: dev db api web cctv seed test

# Load backend/.env when present (copy from backend/.env.example).
ifneq (,$(wildcard backend/.env))
include backend/.env
export
endif

# Start postgres, then the API, cctv-ai and the web app together (Ctrl+C stops all).
dev: db
	@trap 'kill 0' INT TERM; \
	$(MAKE) cctv & \
	$(MAKE) api & \
	$(MAKE) web & \
	wait

# PostgreSQL only (data kept in the pgdata volume).
db:
	docker compose up -d --wait postgres

# Go API on :8080; runs migrations and seeds on start.
api:
	cd backend && go run ./cmd/api

# CCTV team's service on 127.0.0.1:8090 (cameras, frames, water levels).
# go.dev.mod lets Go 1.25 build it; cctv-ai reads its key from CCTV_API_KEY,
# so the core's CCTV_AI_KEY is passed under that name (empty = no key).
cctv:
	cd services/cctv-ai && GOTOOLCHAIN=local go build -modfile=go.dev.mod -o bin/cctv-ai ./cmd/cctv-ai && \
	CCTV_API_KEY="$(CCTV_AI_KEY)" ./bin/cctv-ai serve

# Next.js dev server on :3000.
web:
	cd web && PORT=3000 npm run dev

# Run migrations and seed data, then exit.
seed: db
	cd backend && go run ./cmd/api -seed-only

test:
	cd backend && go vet ./... && go test ./...
