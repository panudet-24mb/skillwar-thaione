.PHONY: dev db api web seed test

# Load backend/.env when present (copy from backend/.env.example).
ifneq (,$(wildcard backend/.env))
include backend/.env
export
endif

# Start postgres, then the API and the web app together (Ctrl+C stops both).
dev: db
	@trap 'kill 0' INT TERM; \
	$(MAKE) api & \
	$(MAKE) web & \
	wait

# PostgreSQL only (data kept in the pgdata volume).
db:
	docker compose up -d --wait postgres

# Go API on :8080; runs migrations and seeds on start.
api:
	cd backend && go run ./cmd/api

# Next.js dev server on :3000.
web:
	cd web && PORT=3000 npm run dev

# Run migrations and seed data, then exit.
seed: db
	cd backend && go run ./cmd/api -seed-only

test:
	cd backend && go vet ./... && go test ./...
