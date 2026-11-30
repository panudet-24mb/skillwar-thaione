.PHONY: dev db api web cctv ocr ocr-setup seed test

# Load backend/.env when present (copy from backend/.env.example).
ifneq (,$(wildcard backend/.env))
include backend/.env
export
endif

# Start postgres, then cctv-ai, the OCR service, the API and the web app together (Ctrl+C stops all).
# The OCR service needs `make ocr-setup` once; without it `make ocr` fails and ID card sign-in is off.
dev: db
	@trap 'kill 0' INT TERM; \
	$(MAKE) cctv & \
	$(MAKE) ocr & \
	$(MAKE) api & \
	$(MAKE) web & \
	wait

# One-time: Python 3.12 venv and the OpenThai2.2-OCR-Text model (about 8 MB) in ocr/models/.
ocr-setup:
	cd ocr && uv venv --python 3.12 .venv && uv pip install --python .venv/bin/python -r requirements.txt
	cd ocr && .venv/bin/python -c "from huggingface_hub import snapshot_download; snapshot_download('iapp/OpenThai2.2-OCR-Text-20261127', local_dir='models/OpenThai2.2-OCR-Text', allow_patterns=['*.onnx','*.yml','*.json','*.txt','runtime/*','NOTICE'], ignore_patterns=['dewarp/*'])"

# Card OCR service on 127.0.0.1:8091 (ID card sign-in). 8090 is cctv-ai.
ocr:
	cd ocr && .venv/bin/uvicorn app:app --host 127.0.0.1 --port 8091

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
	cd ocr && .venv/bin/python -m pytest -q
	cd web && npm test
