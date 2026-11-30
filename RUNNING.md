# วิธีรัน ThaiOne Core Platform

ระบบมี 5 ส่วน: PostgreSQL (Docker), Go API (`backend/`, พอร์ต 8080), service กล้องและระดับน้ำของทีม CCTV (`services/cctv-ai/`, พอร์ต 8090), OCR บัตรประชาชน (`ocr/`, Python, พอร์ต 8091) และเว็บ Next.js (`web/`, พอร์ต 3000) ผู้ช่วย AI ใช้ Ollama บนเครื่องนี้

## สิ่งที่ต้องมี

- Go 1.25+, Node 20+ (ทดสอบกับ Node 25), Docker
- Ollama 0.40 ขึ้นไป (`qwen3.5` ใช้กับ Ollama รุ่นเก่ากว่านี้ไม่ได้) ที่ `http://localhost:11434` พร้อมโมเดล `qwen3.5:9b` (`ollama pull qwen3.5:9b`, ประมาณ 7.6 GB) ถ้ายังไม่มี ให้ตั้ง `OLLAMA_MODEL=qwen2.5:7b`

## เริ่มครั้งแรก

```bash
cp backend/.env.example backend/.env     # แล้วเปลี่ยน JWT_SECRET และ CCTV_API_KEY
cp web/.env.example web/.env.local
(cd web && npm install)
make ocr-setup                           # ครั้งเดียว: venv Python 3.12 (ต้องมี uv) + โมเดล OpenThai2.2-OCR-Text ~8 MB
make dev                                 # postgres + cctv-ai + ocr + api + web ในคำสั่งเดียว (Ctrl+C หยุดทั้งหมดยกเว้น postgres)
```

เปิด `http://localhost:3000` (เว็บ) และ `http://localhost:8080/api/v1/health` (ต้องได้ `{"status":"ok"}` และ `checks.cctv_ai` เป็น `ok`) หน้าแดชบอร์ดกล้องของทีม CCTV อยู่ที่ `http://127.0.0.1:8090/`

ตอน API เริ่ม ระบบจะสร้างตาราง (migration) และ seed เอง:
- คู่มือสำหรับประชาชน 4,429 รายการจาก `research/onegov/data/service-handbook-opdc.csv` (นำเข้าเฉพาะตอนตารางว่าง log บอกจำนวน `imported`)
- แบบฟอร์ม 2 แบบ: หนังสือมอบอำนาจ (`power_of_attorney`) และคำร้องทั่วไป (`general_petition`)
- บัญชีเจ้าหน้าที่จาก `STAFF_PHONES`

## คำสั่งใน Makefile

| คำสั่ง | ทำอะไร |
|---|---|
| `make dev` | postgres + cctv-ai + api + web |
| `make db` | เฉพาะ PostgreSQL (ข้อมูลอยู่ใน volume `pgdata` อยู่รอดหลังรีสตาร์ต) |
| `make api` | Go API (`cd backend && go run ./cmd/api`) |
| `make cctv` | build และรัน `services/cctv-ai` ที่ `127.0.0.1:8090` |
| `make web` | `cd web && npm run dev` |
| `make seed` | migration และ seed แล้วจบ |
| `make test` | `go vet ./...` และ `go test ./...` ใน `backend/` |

## ค่า environment (`backend/.env`)

| ตัวแปร | ความหมาย | ค่าเริ่มต้น |
|---|---|---|
| `DATABASE_URL` | PostgreSQL | ต้องตั้ง (ตัวอย่างใน `.env.example`) |
| `JWT_SECRET` | secret ของ token อย่างน้อย 16 ตัวอักษร | ต้องตั้ง |
| `CCTV_API_KEY` | key ที่ระบบ CCTV ส่งใน header `X-API-Key` | ต้องตั้ง |
| `STAFF_PHONES` | เบอร์เจ้าหน้าที่ คั่นด้วยจุลภาค | ว่าง |
| `OLLAMA_URL` | Ollama | `http://localhost:11434` |
| `OLLAMA_MODEL` | โมเดล | `qwen3.5:9b` |
| `OLLAMA_THINK` | `true` หรือ `false` บังคับโหมด thinking (ว่าง = ปิดสำหรับโมเดล qwen3) | ว่าง |
| `HANDBOOK_CSV` | ไฟล์คู่มือ | `../research/onegov/data/service-handbook-opdc.csv` |
| `WEB_ORIGIN` | origin ที่อนุญาต CORS คั่นด้วยจุลภาค | `http://localhost:3000` |
| `PORT` | พอร์ต API | `8080` |
| `CCTV_AI_URL` | service `services/cctv-ai` | `http://127.0.0.1:8090` |
| `CCTV_AI_KEY` | key ของ cctv-ai ส่งเป็น `Authorization: Bearer` (`make cctv` ส่งค่านี้ให้ cctv-ai เป็น `CCTV_API_KEY`) | ว่าง (ไม่ใช้ key) |
| `ALERT_INTERVAL` | รอบตรวจแจ้งเตือน เช่น `3m`, `90s` (`0` = ปิด) รอบแรกเริ่ม 20 วินาทีหลัง API เริ่ม | `3m` |
| `TEST_DATABASE_URL` | ฐานข้อมูลสำหรับเทสต์ store (ไม่ตั้ง = ข้ามเทสต์นั้น) | ว่าง |
| `OCR_URL` | service OCR บัตรประชาชน (`ocr/`) | `http://127.0.0.1:8091` |
| `NATIONAL_ID_SECRET` | key ของ HMAC และการเข้ารหัสเลขบัตร (ห้ามเปลี่ยนหลังมีผู้ใช้) | ใช้ `JWT_SECRET` |
| `KIOSK_DATA_KEY` | hex 64 ตัว เข้ารหัสค่าที่กรอกในตู้ kiosk | ได้จาก `JWT_SECRET` (สำหรับพัฒนาเท่านั้น) |
| `ELEVENLABS_API_KEY` | key ของ ElevenLabs สำหรับเสียงพูด `POST /tts` ใส่ใน `backend/.env` เท่านั้น ห้าม commit | ว่าง (= `/tts` ตอบ 503 และเว็บใช้เสียงของเบราว์เซอร์) |
| `ELEVENLABS_VOICE_ID` | เสียงที่ใช้ | `cgSgspJ2msm6clMCkdW9` |
| `ELEVENLABS_MODEL` | โมเดลเสียง (ส่ง `language_code=th` ทุกครั้ง; `eleven_flash_v2_5` ไม่รองรับภาษาไทย) | `eleven_v3` |
| `TTS_CACHE_DIR` | โฟลเดอร์เก็บเสียงที่สร้างแล้ว (`<sha256>.mp3`, ไม่อยู่ใน git) | `data/tts` |

เว็บ (`web/.env.local`): `NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1`

## เสียงพูดจาก ElevenLabs

น้องวันในหน้า `/avatar` (ตู้ kiosk) อ่านคำตอบด้วยเสียง ElevenLabs และหน้า `/chat` มีปุ่ม "ฟัง" ใต้คำตอบของบอททุกข้อความ เว็บเรียก `POST /api/v1/tts` `{"text":"..."}` (สูงสุด 600 ตัวอักษร, คำตอบยาวแบ่งส่งทีละไม่เกิน 500 ตัวอักษร) ได้ `audio/mpeg` กลับมา ก่อนอ่านเว็บตัดบรรทัด `ที่มา: ...` และแท็ก `[S1]` ออก ถ้าเรียก `/tts` ไม่ได้ (ไม่มี key, เกินโควตา, เน็ตหลุด) จะใช้ speechSynthesis th-TH ของเบราว์เซอร์แทน ประโยคคงที่ของน้องวัน (ทักทาย, ไมค์ใช้ไม่ได้) ยังใช้ไฟล์เสียงที่อัดไว้ใน `web/public/assets/voice`

- API เก็บเสียงที่สร้างแล้วใน `backend/data/tts/<sha256 ของ voice+model+ข้อความ>.mp3` ข้อความเดิมครั้งต่อไปไม่เรียก ElevenLabs อีก (header `X-TTS-Cache: hit`)
- จำกัด 30 ครั้งต่อนาทีต่อ IP (เกินได้ 429 `rate_limited`) เพื่อไม่ให้ key ถูกใช้จนหมดโควตา ElevenLabs ไม่ตอบใน 20 วินาทีได้ 502 `tts_failed`
- ทดสอบ: `curl -s -o /tmp/hi.mp3 -w '%{http_code} %{size_download} %{time_total}\n' -H 'Content-Type: application/json' -d '{"text":"สวัสดีค่ะ"}' http://localhost:8080/api/v1/tts`

## เข้าสู่ระบบด้วยบัตรประชาชน

หน้า `/login` เปิดกล้องแล้วให้ผู้ใช้ถือบัตรประชาชนด้านหน้าในกรอบ เมื่อภาพนิ่งราว 0.8 วินาที ระบบถ่าย 3 ภาพ เรียงตามความคม แล้วส่ง `POST /auth/id-card` (multipart `file` 1 ถึง 3 ภาพ) ไม่มีปุ่มสแกนและไม่ต้องกรอกฟอร์ม

การสแกนยังไม่ใช่การเข้าสู่ระบบ: `POST /auth/id-card` คืนข้อมูลที่อ่านได้ (`card.card_no`, `full_name`, `full_name_en`), `existing` (มีบัญชีแล้วหรือยัง) และ `scan_token` หน้าเว็บแสดง modal "ข้อมูลนี้เป็นของคุณใช่ไหม" เมื่อผู้ใช้กด "ใช่" จึงเรียก `POST /auth/id-card/confirm` `{"scan_token"}` เพื่อลงทะเบียนหรือเข้าสู่ระบบ ถ้ากด "ไม่ใช่ สแกนใหม่" กล้องเริ่มสแกนใหม่และไม่มีบัญชีถูกสร้าง `scan_token` เข้ารหัส AES-GCM (เบราว์เซอร์อ่านหรือแก้ไม่ได้) และหมดอายุใน 5 นาที

- API ส่งแต่ละภาพไป `ocr/` ซึ่งใช้ [OpenThai2.2-OCR-Text](https://huggingface.co/iapp/OpenThai2.2-OCR-Text-20261127) (รันบน CPU) แล้วแยกเลข 13 หลักและชื่อไทย/อังกฤษด้วย `ocr/card_parser.py` (สเปก `card-ocr-camera-portable-spec.md` ข้อ 6.1, 6.3, 6.5)
- รับเลขเมื่อ checksum ถูก และอ่านได้ "มั่นใจ" หรือได้เลขเดียวกันจาก 2 ภาพ ไม่รับใบขับขี่ บัตรธนาคาร บัตรนักเรียน และบัตรต่างด้าว (ยังไม่รองรับในขั้นนี้)
- ครั้งแรกที่สแกนเป็นการลงทะเบียน ครั้งต่อไปเป็นการเข้าสู่ระบบ ระบบหาผู้ใช้จาก HMAC ของเลขบัตร
- เลขบัตรเก็บ 2 แบบ: `national_id_hmac` (ค้นหา) และ `national_id_enc` (AES-GCM ใช้เติมช่องเลขบัตรในแบบฟอร์ม) ไม่เก็บเลขจริงและไม่เก็บภาพบัตร หน้าเว็บได้แค่เลขที่ปิดไว้ `x-xxxx-xxxxx-56-3`
- ตั้ง `NATIONAL_ID_SECRET` ใน `backend/.env` (ถ้าไม่ตั้งจะใช้ `JWT_SECRET` แทนและเขียนเตือนใน log) **ห้ามเปลี่ยนค่านี้หลังมีผู้ใช้** ไม่อย่างนั้นสแกนบัตรเดิมจะเป็นบัญชีใหม่และเปิดเลขบัตรเดิมไม่ได้
- `OCR_URL` ค่าเริ่มต้น `http://127.0.0.1:8091` · `OCR_DEBUG=1` ใน environment ของ `ocr/` พิมพ์ข้อความที่อ่านได้ลง log (มีข้อมูลบนบัตร ห้ามเปิดบนเครื่องจริง)
- ทดสอบโดยไม่ใช้กล้อง: `swift ocr/tools/make_sample_card.swift ocr/.tmp/sample.png "1 1037 01234 56 3" "นาย สมชาย ขันดี" "Mr. Somchai" "Khantee"` (ข้อมูลสมมติ) แล้ว `curl -F file=@ocr/.tmp/sample.png -F file=@ocr/.tmp/sample.png http://localhost:8080/api/v1/auth/id-card`

**ข้อจำกัด**: การสแกนบัตรไม่ได้พิสูจน์ว่าเป็นเจ้าของบัตร ใครถือบัตรหรือภาพถ่ายบัตรก็เข้าบัญชีได้ (สเปกข้อ 7) ใช้สาธิตเท่านั้น ยังไม่มีการหาขอบบัตรด้วย OpenCV การดัดภาพให้ตรง และการกันแสงสะท้อน (สเปกข้อ 3) ระบบตัดภาพตามกรอบแนะนำบนจอ ผู้ใช้จึงต้องวางบัตรให้อยู่ในกรอบ

## บัญชีเจ้าหน้าที่

เบอร์ใน `STAFF_PHONES` (ตัวอย่าง `0900000001`) ได้บทบาท `staff` ทุกครั้งที่ API เริ่ม เข้าสู่ระบบด้วยเบอร์นั้นที่ "สำหรับเจ้าหน้าที่" ใต้กล้องในหน้า `/login` แล้วใช้หน้า `/admin` ได้ endpoint `POST /auth/login` ด้วยเบอร์ยังเปิดอยู่สำหรับทุกเบอร์ (เบอร์อื่นเป็น `citizen`) ควรจำกัดให้เฉพาะเจ้าหน้าที่ก่อนใช้จริง

## ข้อจำกัดที่ต้องรู้

- **ไม่มี OTP**: ใครรู้เบอร์ก็เข้าบัญชีนั้นได้ ใช้สาธิตเท่านั้น ต้องเพิ่ม OTP หรือ ThaID ก่อนเปิดให้ประชาชนใช้
- **URL แบบฟอร์มต้นฉบับ** (`source_url`) ยังว่างทั้ง 2 แบบ เพราะยังไม่ได้ยืนยันหน้าเว็บที่หน่วยงานเผยแพร่ ช่องของแบบฟอร์มจัดตามแบบหนังสือมอบอำนาจและคำร้องทั่วไปที่ใช้กันทั่วไป เมื่อได้ URL ที่ยืนยันแล้ว ให้ใส่ใน `backend/internal/forms/templates.go` แล้วรีสตาร์ต API (seed อัปเดตแบบฟอร์มทุกครั้งที่เริ่ม)
- **ร่างฟอร์มจากแชทไม่ถูกบันทึก** ผู้ใช้ต้องกดยืนยันในหน้าเว็บ ซึ่งเรียก `POST /submissions` และ `POST /requests`
- **ประวัติแชท** เก็บในฐานข้อมูลเฉพาะผู้ที่เข้าสู่ระบบ ผู้ใช้ที่ไม่เข้าสู่ระบบมีบริบทในหน่วยความจำ 1 ชั่วโมงเพื่อให้กรอกฟอร์มต่อเนื่องได้ และหายเมื่อรีสตาร์ต API
- **การค้นคู่มือ** ใช้ trigram ของชื่อกระบวนงาน หน่วยงาน และหมวด (โหลดเข้าหน่วยความจำครั้งแรกที่ค้น) และแปลงคำที่คนใช้บ่อยเป็นคำในคู่มือ เช่น "บัตรประชาชน" เป็น "บัตรประจำตัวประชาชน" ยังไม่มี embedding
- **เวลาตอบ** (วัดบนเครื่องนี้ Apple M4 Pro 24 GB กับ `qwen3.5:9b` บน Ollama 0.40.19): token แรกมาใน 1.2 ถึง 3.8 วินาทีเมื่อโมเดลโหลดแล้ว; คำถามแรกหลังเปิดเครื่องใช้ประมาณ 10 วินาทีเพราะต้องโหลดโมเดลเข้าหน่วยความจำ
- **ข้อมูล CCTV** มาจาก 2 ทาง: ทีม CCTV ส่ง metadata เข้า `POST /cctv/observations` (`source = ingest`) และ core ดึงภาพสดจาก cctv-ai ให้ qwen3.5 วิเคราะห์เองตอนตอบแชทหรือตอนตรวจแจ้งเตือน (`source = vision`) ผลวิเคราะห์ของกล้องเดียวกันใช้ซ้ำได้ 2 นาที
- **Docker image ของ API**: `docker compose up` สร้าง image จาก `backend/Dockerfile` ซึ่งต้องโหลด Go modules จากอินเทอร์เน็ต บนเครื่องนี้ container ต่อ `proxy.golang.org` ไม่ได้ ให้ใช้ `make dev` (รัน API บนเครื่องโดยตรง) ไปก่อน

## ส่งข้อมูล CCTV ตัวอย่าง

```bash
curl -X POST http://localhost:8080/api/v1/cctv/observations \
  -H "Content-Type: application/json" -H "X-API-Key: <CCTV_API_KEY>" \
  --data @contracts/examples/cctv-observation.json
```

## รัน cctv-ai คู่กับ core

`services/cctv-ai/` คือ service ของทีม CCTV (merge มาจาก `feat/cctv-ai`) ให้ข้อมูลกล้องสาธารณะ ภาพล่าสุด และระดับน้ำคลองใน กทม. core เรียกที่ `CCTV_AI_URL`

```bash
make cctv        # build แล้วรันที่ 127.0.0.1:8090 (make dev รันให้แล้ว)
curl -s http://127.0.0.1:8090/healthz
```

- **Go 1.25 (แก้เฉพาะเครื่อง dev)**: `services/cctv-ai/go.mod` ระบุ `go 1.27.4` แต่เครื่องนี้มี Go 1.25.3 และดาวน์โหลด toolchain ใหม่ไม่ได้เสมอ `make cctv` จึง build ด้วย `GOTOOLCHAIN=local go build -modfile=go.dev.mod` โดย `services/cctv-ai/go.dev.mod` มีแค่บรรทัด module กับ `go 1.25` ไม่ได้แก้ `go.mod` ของทีม ถ้าเครื่องมี Go 1.27 แล้วใช้ `go build ./cmd/cctv-ai` ตาม README ของทีมได้เลย
- ถ้าครั้งแรกยังไม่มีรายชื่อกล้อง ให้รัน `cd services/cctv-ai && ./bin/cctv-ai refresh` ก่อน
- ถ้า cctv-ai ไม่ทำงาน core ยังเปิดได้ `/health` แสดง `cctv_ai: "error: ..."` แต่ status ยังเป็น `ok` แชทเรื่องจราจรตอบจาก observation ใน DB และบอกผู้ใช้ว่ากล้องสดใช้งานไม่ได้

## ผู้ช่วย AI ทำงานอย่างไร (classify, retrieve, generate)

แต่ละคำถามผ่าน 3 ขั้น และส่ง event `trace` ให้เว็บแสดงว่าทำอะไรไปบ้าง

1. **classify** จำแนกเจตนา `gov_service`, `traffic`, `flood`, `form`, `general` และชื่อสถานที่ ถ้า keyword มั่นใจ (เช่น "ตอนนี้อโศกรถติดไหม" ได้ traffic + อโศก) ข้ามการเรียกโมเดล ไม่อย่างนั้นเรียก qwen3.5 แบบสั้น (`format: json`, ไม่ thinking, `num_predict` 60) ถ้าโมเดลตอบ JSON ไม่ถูก กลับไปใช้ keyword
2. **retrieve** ตามเจตนา: คู่มือประชาชน (gov_service, general), กล้องจาก cctv-ai สูงสุด 2 ตัว + ภาพล่าสุดให้ qwen3.5 ประเมินความหนาแน่น จำนวนรถ และน้ำขัง แล้วบันทึกเป็น `cctv_observations` ที่ `source = 'vision'` + observation ใน DB (traffic), flood-watch และสถานีวัดน้ำใกล้สถานที่ (flood), รายการแบบฟอร์ม (form)
3. **generate** ตอบจากข้อมูลที่ค้นได้ มี tools ของแบบฟอร์ม และ tools ของ cctv-ai (ผ่าน `POST /v1/tools/call`) สำหรับคำถามต่อ (คำถามเรื่องบริการภาครัฐอย่างเดียวได้เฉพาะ tools ของแบบฟอร์ม เพื่อตอบเร็วขึ้น)

เวลาที่วัดได้บนเครื่องนี้ (Apple M4 Pro, `qwen3.5:9b`, Ollama 0.40.19, โมเดลโหลดแล้ว, 2026-11-30):

| คำถาม | classify | retrieve | token แรก | ทั้งหมด |
|---|---|---|---|---|
| ตอนนี้อโศกรถติดไหม (2 กล้อง + vision) | 0 ms (keyword) | 4.0 วินาที (vision 2.1 + 2.0) | 9.7 วินาที | 11.0 วินาที |
| บัตรประชาชนหมดอายุ ต้องทำยังไง | 0 ms (keyword) | 0.1 วินาที | 4.7 วินาที | 6.0 วินาที |
| ไปสยามตอนนี้โอเคไหม | 0.54 วินาที (model) | 3.8 วินาที | 12.0 วินาที | 13.4 วินาที (โมเดลเรียก tool เพิ่ม 2 ครั้ง) |

Ollama ทำทีละคำขอ ถ้า watcher ของแจ้งเตือนกำลังวิเคราะห์ภาพอยู่ แชทจะรอคิวนั้นก่อน

## แจ้งเตือน (สาธิต)

```bash
API=http://localhost:8080/api/v1
TOKEN=$(curl -s -X POST $API/auth/login -H 'Content-Type: application/json' -d '{"phone":"0812345678"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["token"])')
STAFF=$(curl -s -X POST $API/auth/login -H 'Content-Type: application/json' -d '{"phone":"0900000001"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["token"])')
curl -s -X POST $API/alerts/subscriptions -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"place":"อโศก"}'
curl -s $API/admin/alerts/run -H "Authorization: Bearer $STAFF"     # ตรวจทันที ไม่ต้องรอ ALERT_INTERVAL
curl -s $API/alerts -H "Authorization: Bearer $TOKEN"
```

ได้ข้อความเช่น "ตอนนี้อโศกรถติดหนักมาก เลี่ยงได้ควรเลี่ยงนะ (กล้อง TF-RW-03 อโศก-เพชร 13:42)" (ระดับ `high` หรือ `severe` เท่านั้น) และแจ้งเตือนสาธารณะของสถานีวัดน้ำระดับ `warning` หรือ `critical` ไม่ส่งซ้ำที่เดิมระดับเดิมภายใน 30 นาที

## เทสต์

```bash
cd backend && go vet ./... && go test ./internal/...
# เทสต์ store กับ PostgreSQL จริง (ใช้ฐานข้อมูลแยก ไม่ปนข้อมูลสาธิต)
docker compose exec postgres createdb -U thaione thaione_test
cd backend && TEST_DATABASE_URL='postgres://thaione:thaione@localhost:5432/thaione_test?sslmode=disable' go test ./internal/store/
```

API contract สำหรับทีม Web, Kiosk และ CCTV อยู่ที่ `contracts/openapi.yaml` และ `contracts/README.md`
