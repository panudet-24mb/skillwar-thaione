# Code Summary: ThaiOne Core Platform

ทำตามแผน `code-generation-plan.md` ครบ 14 ขั้น จาก `requirements.md` (FR1 ถึง FR7, NFR1 ถึง NFR7)

## ไฟล์ที่สร้าง

- `backend/`: Go API (`cmd/api`, `internal/{api,auth,ai,forms,requests,store,seed,config,model}`), `migrations/001_init.sql`, `Dockerfile`, `.env.example`
- `web/`: Next.js 16 (App Router) หน้า `/`, `/chat`, `/avatar`, `/login`, `/requests`, `/requests/[id]`, `/documents/[id]`, `/admin`, PWA (`app/manifest.ts`, `app/icon.tsx`, `public/sw.js`), `lib/{api,sse,mascot,speech,...}.ts`, รูปและเสียงคัดลอกจาก `mockup/assets/`
- `contracts/openapi.yaml`, `contracts/README.md`, `contracts/examples/cctv-observation.json`
- `docker-compose.yml`, `Makefile`, `RUNNING.md`, `.dockerignore`

## การตัดสินใจหลัก

- ค้นคู่มือ 4,429 กระบวนงานด้วย trigram coverage ในหน่วยความจำ Go เพราะ `word_similarity` ของ pg_trgm จัดอันดับข้อความภาษาไทยผิด (ภาษาไทยไม่มีช่องว่าง) คอลัมน์ `search_text` และ GIN index ยังอยู่ตามแผน
- แชทของคนที่ยังไม่เข้าสู่ระบบเก็บบริบทในหน่วยความจำ 1 ชั่วโมง ไม่บันทึกลงฐานข้อมูล
- ร่างฟอร์มจากแชทไม่บันทึกที่ backend ผู้ใช้ต้องกดยืนยันเองในหน้าเว็บ แล้วเว็บจึงเรียก `POST /submissions` และ `POST /requests`
- `Makefile` เป้าหมาย `web` กำหนด `PORT=3000` เพราะค่า `PORT=8080` จาก `backend/.env` ไปทำให้ Next.js ขึ้นที่ 8080 และกันไม่ให้ API ขึ้น (แก้หลังทดสอบรันจริง)

## ผลการทดสอบ

- `cd backend && go vet ./... && go test ./internal/...`: ผ่าน 39 เทสต์ (store 4 เทสต์ข้ามเมื่อไม่มี `TEST_DATABASE_URL`, รันกับ `thaione_test` แล้วผ่าน 39/39)
- `cd web && npx vitest run lib`: ผ่าน 16/16
- `cd web && npm run build`: ผ่าน ไม่มี type error
- รันจริง: `/health` ตอบ `{"checks":{"ai":"ok","db":"ok"},"status":"ok"}`, นำเข้าคู่มือ 4,429 แถว, login ด้วยเบอร์ได้ token, `/chat` ตอบเรื่องต่ออายุบัตรประชาชนพร้อมแหล่งข้อมูล "การขอมีบัตรประจำตัวประชาชนใหม่กรณีบัตรเดิมหมดอายุ", คำถามจราจรได้ event `cctv`, การเรียก tool ได้ร่างคำร้องทั่วไป, ทุกหน้าเว็บตอบ 200

## เทสต์ที่เขียนแต่ยังไม่ได้รันในขั้นนี้

- การทดสอบในเบราว์เซอร์จริงของภาพ 3D, ไมค์ th-TH, การพูดตอบ และการติดตั้ง PWA บนมือถือ: ต้องทดสอบด้วยมือใน Chrome
- `docker compose build api`: ล้มเพราะ container ต่อ `proxy.golang.org` ไม่ได้ ตอนนี้รัน API บนเครื่องด้วย `make api`

## ส่วนที่ต่างจากแผน

- โมเดลที่ใช้ตอนนี้คือ `qwen2.5:7b` (ตั้งใน `backend/.env`) เพราะ `qwen3.5:9b` กำลังดาวน์โหลด พอโหลดเสร็จให้เปลี่ยน `OLLAMA_MODEL=qwen3.5:9b` แล้วรีสตาร์ต API
- `source_url` ของแบบฟอร์มทั้ง 2 แบบยังว่าง เพราะยังไม่ได้ยืนยัน URL ต้นฉบับ (บันทึกไว้ใน `RUNNING.md`)
- NFR2 (token แรกภายใน 5 วินาที): ผ่านสำหรับคำถามทั่วไป (4.3 ถึง 4.95 วินาที) และคำถาม CCTV (1.5 วินาที) แต่ไม่ผ่านสำหรับคำถามที่ต้องเรียก tool ก่อน (7.5 วินาที) วัดกับ `qwen2.5:7b`
- หน้าแรกไม่ได้ทำ autoplay, typewriter และ View Transitions ของ mockup
- แก้หลังผู้ใช้ทดสอบ: คำถามที่ส่งมาจากหน้าแรก (`/chat?q=`) ค้างที่จุดสามจุดตลอด เพราะ cleanup ของ `useChat` ยกเลิก request ระหว่างที่ React StrictMode mount ซ้ำ แก้ใน `web/lib/useChat.ts` และตรวจด้วย headless Chrome แล้วว่าคำตอบขึ้นภายใน 5 วินาที
