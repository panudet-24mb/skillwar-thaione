.PHONY: dev db api web ocr ocr-setup seed test

# Load backend/.env when present (copy from backend/.env.example).
ifneq (,$(wildcard backend/.env))
include backend/.env
export
endif

# Start postgres, then the OCR service, the API and the web app together (Ctrl+C stops them).
dev: db
	@trap 'kill 0' INT TERM; \
	$(MAKE) ocr & \
	$(MAKE) api & \
	$(MAKE) web & \
	wait

# One-time: Python 3.12 venv and the OpenThai2.2-OCR-Text model (about 8 MB) in ocr/models/.
ocr-setup:
	cd ocr && uv venv --python 3.12 .venv && uv pip install --python .venv/bin/python -r requirements.txt
	cd ocr && .venv/bin/python -c "from huggingface_hub import snapshot_download; snapshot_download('iapp/OpenThai2.2-OCR-Text-20261127', local_dir='models/OpenThai2.2-OCR-Text', allow_patterns=['*.onnx','*.yml','*.json','*.txt','runtime/*','NOTICE'], ignore_patterns=['dewarp/*'])"

# Card OCR service on 127.0.0.1:8090 (ID card sign-in).
ocr:
	cd ocr && .venv/bin/uvicorn app:app --host 127.0.0.1 --port 8090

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
	cd ocr && .venv/bin/python -m pytest -q
	cd web && npm test
