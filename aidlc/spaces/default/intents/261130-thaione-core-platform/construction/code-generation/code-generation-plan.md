# Code Generation Plan: ThaiOne Core Platform

## Summary

- Builds: Go API กลาง + PostgreSQL + ผู้ช่วย AI (Qwen3.5-9B ผ่าน Ollama) + ฟอร์มภาครัฐ + คำขอ, OpenAPI contract และหน้าเว็บ Next.js ที่ย้ายจาก mockup (โหมดน้องช้าง, โหมด avatar 3D, หน้า admin)
- Touches: `backend/` (ใหม่), `web/` (ใหม่), `contracts/openapi.yaml` (ใหม่), `docker-compose.yml`, `Makefile` (ใหม่)
- Tests: ประมาณ 14 unit/handler tests ใน Go (1 ต่อ requirement กลุ่ม FR1 ถึง FR6) และ 2 tests ฝั่งเว็บ
- Adds: 4 data-model elements no requirement asks for, `chat_messages.role`, `handbook.search_text`, `cctv_observations.source`, and the `alert_subscriptions` and `alerts` tables; see Assumptions

ที่มา: `aidlc/spaces/default/intents/261130-thaione-core-platform/inception/requirements-analysis/requirements.md` (FR1 ถึง FR7, NFR1 ถึง NFR7) และ code knowledge base `aidlc/spaces/default/codekb/kiro-workshop/` งานนี้ไม่มี Unit (แผน express) จึงทำรอบเดียว

## Tech Choices

- Backend: Go 1.25, `net/http` (routing pattern ของ Go 1.22+), `github.com/jackc/pgx/v5`, `github.com/golang-jwt/jwt/v5`
- Database: PostgreSQL 16 ใน Docker, extension `pg_trgm` สำหรับค้นข้อความภาษาไทย
- AI: Ollama ที่ `http://localhost:11434` โมเดล `qwen3.5:9b` (แก้ได้ด้วย `OLLAMA_MODEL`), ใช้ `/api/chat` แบบ streaming และ tools
- Frontend: Next.js (App Router, TypeScript), `three` จาก npm, PWA manifest + service worker

## Steps

### Step 1: โครงโปรเจกต์และการตั้งค่า
- [ ] สร้าง `backend/` (`go.mod` module `thaione/backend`, `cmd/api/main.go`, `internal/...`), `web/` (Next.js), `contracts/`
- [ ] `docker-compose.yml` มี `postgres` (volume ถาวร) และ `api`; `Makefile` เป้าหมาย `dev`, `db`, `api`, `web`, `seed`, `test`
- [ ] `backend/.env.example` และ `web/.env.example`: `DATABASE_URL`, `JWT_SECRET`, `CCTV_API_KEY`, `STAFF_PHONES`, `OLLAMA_URL`, `OLLAMA_MODEL`, `HANDBOOK_CSV`, `NEXT_PUBLIC_API_URL` (NFR4)

### Step 2: ตรวจ test runner
- [ ] ยืนยันว่า `cd backend && go test ./...` รันได้ (ยังไม่มีเทสต์เดิมใน repo) และตั้ง `vitest` ใน `web/` คำสั่งอยู่ใน `unit-test-instructions.md`

### Step 3: Data model / database - implement (NFR1)
- [ ] `backend/migrations/001_init.sql` รันอัตโนมัติตอนเริ่ม API:
  - `users` (`id`, `phone` unique, `name`, `role` = citizen/staff, `created_at`) สำหรับ FR2.1, FR2.3
  - `handbook` (`id`, `ministry`, `agency`, `procedure_name`, `procedure_type`, `category`, `days`, `fee`, `doc_count`, `criteria`, `updated_at`, `search_text`) สำหรับ FR3.2, index GIN `pg_trgm` บน `search_text`
  - `chat_messages` (`id`, `user_id`, `session_id`, `role`, `content`, `sources` jsonb, `created_at`) สำหรับ FR3.6
  - `cctv_observations` (`id`, `camera_id`, `location_name`, `lat`, `lng`, `observed_at`, `vehicle_count`, `person_count`, `congestion_level`, `events` jsonb, `received_at`) สำหรับ FR4.1, index (`camera_id`, `observed_at`)
  - `form_templates` (`id`, `code`, `title`, `agency`, `source_url`, `fields` jsonb) สำหรับ FR5.1
  - `form_submissions` (`id`, `template_id`, `user_id`, `data` jsonb, `created_at`) สำหรับ FR5.4
  - `requests` (`id`, `request_no` unique, `user_id`, `submission_id`, `service`, `status`, `created_at`, `updated_at`) สำหรับ FR6.1, FR6.2
  - `request_status_history` (`id`, `request_id`, `from_status`, `to_status`, `changed_by`, `note`, `changed_at`) สำหรับ FR6.2
- [ ] `backend/internal/seed`: นำเข้า `research/onegov/data/service-handbook-opdc.csv` ทั้ง 4,429 แถว (FR3.2), seed `form_templates` 2 แบบ (FR5.1), seed บัญชี staff จาก `STAFF_PHONES`

### Step 4: Data model - tests
- [ ] เทสต์ parser CSV อ่านแถวที่มีขึ้นบรรทัดใหม่ใน `criteria` ได้ และข้ามแถวที่เสียโดยนับจำนวน

### Step 5: Repository / data access - implement
- [ ] `backend/internal/store`: ฟังก์ชันของ users, handbook search (trigram similarity เรียงคะแนน limit 5), chat, cctv latest per camera, forms, submissions, requests + history ใช้ parameterized query ทั้งหมด

### Step 6: Repository - tests
- [ ] เทสต์ store กับ PostgreSQL จริงเมื่อมี `TEST_DATABASE_URL` (ข้ามพร้อมเหตุผลเมื่อไม่มี)

### Step 7: Business logic - implement
- [ ] `internal/auth`: ตรวจเบอร์มือถือไทย `^0[689]\d{8}$` (FR2.2), login แบบเบอร์อย่างเดียว สร้างผู้ใช้ใหม่ ออก JWT 12 ชั่วโมง (FR2.1), middleware บทบาท (FR2.3)
- [ ] `internal/ai`: client Ollama (timeout 120 วินาที, error กลับไปให้ผู้เรียก), system prompt ภาษาไทยที่บังคับตอบจากข้อมูลที่แนบมาเท่านั้นพร้อมแหล่งข้อมูล (FR3.2) และบอกว่าไม่แน่ใจเมื่อไม่พบข้อมูล แนะนำ 1111 / info.go.th (FR3.3), แนบ metadata CCTV ล่าสุดเมื่อคำถามเกี่ยวกับจราจรหรือสถานที่ (FR3.4), tools `list_forms`, `get_form`, `create_form_draft` เพื่อถามข้อมูลทีละช่องและสร้างร่าง (FR3.5)
- [ ] `internal/forms`: ตรวจข้อมูลตาม `fields` ของแบบฟอร์ม (required, ชนิด), เติมชื่อและเบอร์จากโปรไฟล์ (FR5.3), render HTML สำหรับพิมพ์ที่จัดหน้าตามแบบต้นฉบับ (FR5.4)
- [ ] `internal/requests`: ออกเลขคำขอ `TH1-YYYYMMDD-NNNN` (FR6.1), state machine `submitted` ไป `in_review` ไป `approved`/`rejected` ไป `completed` บันทึก history (FR6.2)
- [ ] แบบฟอร์ม 2 แบบ (FR5.1): หนังสือมอบอำนาจ (ช่อง: เขียนที่, วันที่, ผู้มอบ, เลขบัตรผู้มอบ, ที่อยู่ผู้มอบ, ผู้รับมอบ, เลขบัตรผู้รับมอบ, ที่อยู่ผู้รับมอบ, เรื่องที่มอบ, หน่วยงานที่ยื่น) และคำร้องทั่วไป (ช่อง: เขียนที่, วันที่, เรียน, ชื่อผู้ยื่น, เลขบัตร, ที่อยู่, โทรศัพท์, เรื่อง, รายละเอียดคำร้อง, เอกสารแนบ) พร้อม `source_url` ของแบบที่หน่วยงานเผยแพร่

### Step 8: Business logic - tests
- [ ] auth (เบอร์ถูก/ผิด, token, บทบาท), forms (ช่องขาด, เติมโปรไฟล์), requests (เลขคำขอ, transition ที่ห้าม), ai (สร้าง prompt พร้อมแหล่งข้อมูล, ไม่พบข้อมูล, แนบ CCTV) ด้วย Ollama ปลอมผ่าน `httptest`

### Step 9: API / endpoint - implement
- [ ] `/api/v1/health` (FR1.3), `/auth/login`, `/me` (FR2), `/chat` แบบ SSE streaming + `/chat/history` (FR3), `/cctv/observations` POST ด้วย `X-API-Key` และ `/cctv/observations/latest` (FR4), `/forms`, `/forms/{id}`, `/submissions`, `/submissions/{id}`, `/submissions/{id}/document` (FR5), `/requests`, `/requests/{id}`, `/admin/requests`, `/admin/requests/{id}/status` (FR6)
- [ ] error เป็น JSON `{code, message}` ไม่ส่ง stack trace (NFR3), CORS สำหรับ origin ของเว็บ, จำกัดขนาด body 1 MB, ปฏิเสธฟิลด์ที่ไม่รู้จักใน CCTV (FR4.3), citizen เห็นเฉพาะของตัวเอง (FR2.4)
- [ ] `contracts/openapi.yaml` (OpenAPI 3.1) ครบทุก endpoint ข้างบน พร้อม schema และตัวอย่าง (FR1.2)
- [ ] `contracts/README.md` บอกทีม Kiosk, Web, CCTV ว่าเรียกอย่างไร และ `contracts/examples/cctv-observation.json`

### Step 10: API - tests
- [ ] handler tests ด้วย `httptest`: health, login 400, admin 403 สำหรับ citizen, cctv 401 เมื่อไม่มี key และ 400 เมื่อมีฟิลด์แปลก, ดูคำขอของคนอื่นได้ 404

### Step 11: Frontend - implement (FR7)
- [ ] `web/` Next.js: ย้าย `mockup/tokens.css` เป็น global CSS, ย้ายรูปจาก `mockup/assets/` ไป `web/public/assets/`, แยก section ของ `mockup/index.html` เป็น components (FR7.1)
- [ ] `app/page.tsx` หน้าแรกจาก mockup, ช่องถามคำถามส่งไป `/chat` (FR7.1)
- [ ] `app/chat/page.tsx` โหมดถามตอบกับน้องช้าง แสดง streaming, แหล่งข้อมูล, การ์ดร่างฟอร์มพร้อมปุ่มยืนยันยื่น (FR7.3, FR3.5)
- [ ] `app/avatar/page.tsx` โหมด avatar: ช้าง 3D (ย้าย `startMascot` เป็น client component โหลด `three` แบบ dynamic), ไมค์ Web Speech th-TH, พูดตอบด้วย speechSynthesis, fallback เป็นข้อความ (FR7.4)
- [ ] `app/login`, `app/requests`, `app/requests/[id]`, `app/documents/[id]` (FR7.5), `app/admin` (FR7.6)
- [ ] PWA: `app/manifest.ts`, ไอคอน, `public/sw.js` (FR7.2), เคารพ `prefers-reduced-motion` และใช้คีย์บอร์ดได้ (NFR7), `data-testid` บนปุ่มและช่องกรอก

### Step 12: Frontend - tests
- [ ] vitest: ฟังก์ชัน parse SSE ของแชท และ client API แนบ token

### Step 13: Environment / build
- [ ] `backend/Dockerfile` (multi-stage), `make dev` รัน postgres + api + web (NFR5)

### Step 14: Documentation and traceability
- [ ] `RUNNING.md` ที่ root: ขั้นตอนรัน, ค่า environment, บัญชี staff, ข้อจำกัดเรื่อง login ไม่มี OTP
- [ ] code-summary.md และ traceability.json ใน record

### Step 15: เชื่อม service CCTV AI ของทีม `feat/cctv-ai` (คำขอของผู้ใช้ 2026-11-30)
- [x] `backend/internal/cctvai`: client ของ `services/cctv-ai` (`CCTV_AI_URL` ค่าเริ่มต้น `http://127.0.0.1:8090`, `CCTV_AI_KEY` ไม่บังคับ) เรียก `GET /v1/cameras`, `POST /v1/tools/call`, `GET /v1/flood-watch`, `GET /healthz` มี timeout และคืน error ให้ผู้เรียก
- [x] `/health` เพิ่ม check `cctv_ai`

### Step 16: Orchestration classify, retrieve, generate (FR3.1 ถึง FR3.5)
- [x] `internal/ai/orchestrator.go`: ขั้น 1 classify ด้วยโมเดล (JSON: `intents` จาก `gov_service`, `traffic`, `flood`, `form`, `general` และ `place`) พร้อม fallback เป็น keyword เมื่อโมเดลตอบไม่ได้; ขั้น 2 retrieve ตาม intent: คู่มือ (gov_service), กล้องจาก cctv-ai ตาม `place` + ภาพล่าสุด + observation ใน DB (traffic), flood-watch และสถานีวัดน้ำ (flood), รายการฟอร์ม (form); ขั้น 3 generate พร้อม context ที่ค้นได้ ภาพจากกล้อง (qwen3.5 รับภาพ) และ tools ของฟอร์มกับ tools ของ cctv-ai
- [x] ส่ง SSE event `trace` ทุกขั้น (`step`, `detail`, `ms`) ให้เห็นว่าทำอะไรไปบ้าง
- [x] ผลวิเคราะห์ภาพจากกล้องเก็บเป็น `cctv_observations` ที่ `source = 'vision'`
- [x] tests: classify (JSON ถูก, JSON เสียแล้ว fallback), retrieve เลือกแหล่งตาม intent, orchestrator ส่ง trace ครบ 3 ขั้น ด้วยตัวปลอม

### Step 17: แจ้งเตือนผู้ใช้ (FR4.1, FR3.4)
- [x] `POST /api/v1/alerts/subscriptions` (`{place}`), `GET /api/v1/alerts/subscriptions`, `DELETE /api/v1/alerts/subscriptions/{id}`, `GET /api/v1/alerts` (ล่าสุดของฉันและแจ้งเตือนสาธารณะ), `POST /api/v1/alerts/{id}/read`
- [x] `internal/alerts` watcher ทำงานทุก `ALERT_INTERVAL` (ค่าเริ่มต้น 3 นาที): สำหรับแต่ละจุดที่มีคนติดตาม ดึงภาพจาก cctv-ai ให้โมเดลประเมินความหนาแน่น ถ้า `high` หรือ `severe` สร้าง alert ข้อความไทยสั้น เช่น "ตอนนี้อโศกรถติดนะ"; ดึง flood-watch ถ้ามีสถานีระดับ `warning` หรือ `critical` สร้างแจ้งเตือนสาธารณะ; observation ที่ทีม CCTV ส่งเข้ามาระดับ `high`/`severe` ก็สร้าง alert ให้ผู้ติดตามจุดนั้น; ไม่สร้างซ้ำสำหรับจุดและระดับเดิมภายใน 30 นาที
- [x] tests: กันซ้ำ, ระดับที่ต่ำกว่า high ไม่แจ้ง, flood warning สร้างแจ้งเตือนสาธารณะ

### Step 18: หน้าเว็บ
- [x] แชทแสดงขั้นตอน (trace) แบบย่อใต้คำตอบ และการ์ด CCTV แสดงภาพจากกล้อง
- [x] แถบแจ้งเตือนบน header ดึง `GET /alerts` ทุก 30 วินาที แสดง toast เมื่อมีอันใหม่ และปุ่ม "ติดตามจุดนี้" บนการ์ด CCTV
- [x] tests: parse event `trace`

### Step 19: Contract และเอกสาร
- [x] เพิ่ม endpoint และ event ใหม่ใน `contracts/openapi.yaml`, อัปเดต `contracts/README.md`, `RUNNING.md` (วิธีรัน cctv-ai คู่กับ core) และ `Makefile` เป้าหมาย `cctv`

### Step 20: รวมงานทีม `feat/kiosk` (คำขอของผู้ใช้ 2026-11-30)
- [x] merge `feat/kiosk` เข้า `feat/core` แก้ conflict ให้คงทั้งงาน kiosk, CCTV, alerts และ login ด้วยบัตรประชาชน และเทสต์ทั้งหมดผ่าน

### Step 21: เสียงพูดจาก ElevenLabs (คำขอของผู้ใช้ 2026-11-30, FR7.4)
- [x] `POST /api/v1/tts` (`{text}` สูงสุด 600 ตัวอักษร) คืน `audio/mpeg` จาก ElevenLabs (`ELEVENLABS_API_KEY` จาก env เท่านั้น, `ELEVENLABS_VOICE_ID` ค่าเริ่มต้น `cgSgspJ2msm6clMCkdW9`, `ELEVENLABS_MODEL` ค่าเริ่มต้น `eleven_flash_v2_5`), cache ไฟล์ตาม hash ของ voice+model+text, timeout และ error เป็น JSON; ไม่มี key แล้วตอบ 503
- [x] หน้าเว็บ `/avatar` (kiosk) และปุ่มฟังเสียงในแชทเล่นเสียงจาก `/tts` และใช้ speechSynthesis เมื่อเรียกไม่ได้
- [ ] tests: ข้อความยาวเกิน, ไม่มี key, cache hit ไม่เรียก ElevenLabs ซ้ำ

## Assumptions

- `cctv_observations.source` (Step 16): CCTV metadata now comes from two places, the CCTV team's ingest (FR4.1) and the core's own vision check of a live camera frame (FR3.4); the column records which, so answers and alerts can say where a number came from
- `alert_subscriptions` (`id`, `user_id`, `place`, `camera_key`, `created_at`) and `alerts` (`id`, `user_id`, `kind`, `place`, `level`, `message`, `camera_key`, `observed_at`, `read_at`, `created_at`) (Step 17): the person asked on 2026-11-30 for the system to notify users about live conditions such as "ตอนนี้อโศกรถติดนะ"; nothing upstream named these tables, so they are listed here

- `chat_messages.role` (Step 3): FR3.6 ขอให้เก็บประวัติการสนทนา ต้องรู้ว่าข้อความไหนเป็นของผู้ใช้หรือผู้ช่วย จึงเพิ่มคอลัมน์นี้
- `handbook.search_text` (Step 3): FR3.2 ต้องค้นคู่มือ ภาษาไทยไม่มีการตัดคำใน PostgreSQL FTS จึงรวมชื่อกระบวนงาน หน่วยงาน และเงื่อนไขไว้ในคอลัมน์เดียวเพื่อค้นด้วย trigram

## Testing Contract

```json
{
  "version": 1,
  "methodology": "test-after",
  "source": "org",
  "ordering": "implement each applicable testable layer, then write and run that layer's tests.",
  "scope": "express",
  "test_strategy": "minimal",
  "project_type": "brownfield",
  "applicable_notes": [
    {
      "layer": "org",
      "text": "We treat tests as a first-class deliverable in every Bolt. The specific\nmethodology (TDD, BDD, ATDD, or classic test-after) is affirmed at\npractices-discovery and recorded in `team.md` under this heading with explicit\n`Methodology` and `Ordering` fields; Code Generation resolves those fields\nindependently from coverage, tooling, and scope notes.\n\nWhen no posture has been affirmed, our default per scope is:\n- **Methodology**: test-after\n- **Ordering**: implement each applicable testable layer, then write and run\n  that layer's tests.\n- `mvp`, `enterprise`, `feature`, `infra` add an 80% line-coverage\n  floor and CI execution before merge.\n- `bugfix`, `security-patch` add a targeted regression for the specific\n  bug/vulnerability and require the existing suite to remain green.\n- `express` uses the Minimal strategy: requirement-driven unit tests (one per\n  requirement, with a happy-path floor per component); existing tests remain\n  green.\n- `poc`, `refactor`, `workshop`, `classic` add no extra new-test floor and require the\n  existing suite to remain green.\n\nThe active `Test Strategy` still applies in every scope and determines test\nvolume/types. Scope floors are additive; they never reduce or replace the\nselected strategy.\n\nBuild and Test verifies defined coverage floors and affirmed quality targets;\nthey may not be weakened to make a step pass.\n\nAffirm a stricter posture in `team.md` if the team commits to one."
    }
  ],
  "obligations": {
    "strategy": "minimal",
    "strategy_volume": [
      "One verifiable test per requirement at the narrowest effective level.",
      "At least one happy-path unit test per component.",
      "Unit tests are the default; a bugfix/security scope floor may require an integration or E2E regression when that is the narrowest level that reproduces the defect."
    ],
    "scope_floor": [
      "Keep the existing test suite green.",
      "This scope adds no extra new-test floor beyond the selected test strategy."
    ],
    "combination_rule": "Apply every selected-strategy obligation and every scope-floor obligation; neither replaces the other, and a targeted scope regression may add the narrowest necessary test type beyond the strategy default."
  },
  "plan_profile": {
    "methodology": "test-after",
    "runner_step": "Verify the existing test runner/configuration and record the exact unit-scoped command.",
    "runner_ready_before_first_test": true,
    "testable_layers": [
      "Data model / database behavior",
      "Repository / data access",
      "Business logic",
      "API / endpoint",
      "Frontend behavior"
    ],
    "steps": [
      "Project structure and production configuration skeleton.",
      "Verify the existing test runner/configuration and record the exact unit-scoped command.",
      "Data model / database behavior - implement.",
      "Data model / database behavior - write and run its tests after implementation.",
      "Repository / data access - implement.",
      "Repository / data access - write and run its tests after implementation.",
      "Business logic - implement.",
      "Business logic - write and run its tests after implementation.",
      "API / endpoint - implement.",
      "API / endpoint - write and run its tests after implementation.",
      "Frontend behavior - implement.",
      "Frontend behavior - write and run its tests after implementation.",
      "Environment/build configuration.",
      "Documentation and traceability."
    ]
  },
  "input_sha256": "sha256:93cc30bfac56d027325cddc54558e948a7b3c5795d8b95fdf54be9cef18eb687",
  "contract_sha256": "sha256:55ed9576f1182de0615d887392d7d201fa1b6dc3599767f7260b15939c91944b"
}
```
