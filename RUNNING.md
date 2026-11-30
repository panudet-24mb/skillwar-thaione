# วิธีรัน ThaiOne Core Platform

ระบบมี 4 ส่วน: PostgreSQL (Docker), Go API (`backend/`, พอร์ต 8080), เว็บ Next.js (`web/`, พอร์ต 3000) และ OCR บัตรประชาชน (`ocr/`, Python, พอร์ต 8090) ผู้ช่วย AI ใช้ Ollama บนเครื่องนี้

## สิ่งที่ต้องมี

- Go 1.25+, Node 20+ (ทดสอบกับ Node 25), Docker
- Ollama ที่ `http://localhost:11434` พร้อมโมเดล `qwen3.5:9b` (`ollama pull qwen3.5:9b`) ถ้ายังไม่มี ให้ตั้ง `OLLAMA_MODEL=qwen2.5:7b` ซึ่งใช้ทดสอบวันนี้

## เริ่มครั้งแรก

```bash
cp backend/.env.example backend/.env     # แล้วเปลี่ยน JWT_SECRET และ CCTV_API_KEY
cp web/.env.example web/.env.local
(cd web && npm install)
make ocr-setup                           # ครั้งเดียว: venv Python 3.12 (ต้องมี uv) + โมเดล OpenThai2.2-OCR-Text ~8 MB
make dev                                 # postgres + ocr + api + web ในคำสั่งเดียว (Ctrl+C หยุดทั้งหมด)
```

เปิด `http://localhost:3000` (เว็บ) และ `http://localhost:8080/api/v1/health` (ต้องได้ `{"status":"ok"}`)

ตอน API เริ่ม ระบบจะสร้างตาราง (migration) และ seed เอง:
- คู่มือสำหรับประชาชน 4,429 รายการจาก `research/onegov/data/service-handbook-opdc.csv` (นำเข้าเฉพาะตอนตารางว่าง log บอกจำนวน `imported`)
- แบบฟอร์ม 2 แบบ: หนังสือมอบอำนาจ (`power_of_attorney`) และคำร้องทั่วไป (`general_petition`)
- บัญชีเจ้าหน้าที่จาก `STAFF_PHONES`

## คำสั่งใน Makefile

| คำสั่ง | ทำอะไร |
|---|---|
| `make dev` | postgres + api + web |
| `make db` | เฉพาะ PostgreSQL (ข้อมูลอยู่ใน volume `pgdata` อยู่รอดหลังรีสตาร์ต) |
| `make api` | Go API (`cd backend && go run ./cmd/api`) |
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
| `TEST_DATABASE_URL` | ฐานข้อมูลสำหรับเทสต์ store (ไม่ตั้ง = ข้ามเทสต์นั้น) | ว่าง |

เว็บ (`web/.env.local`): `NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1`

## เข้าสู่ระบบด้วยบัตรประชาชน

หน้า `/login` เปิดกล้องแล้วให้ผู้ใช้ถือบัตรประชาชนด้านหน้าในกรอบ เมื่อภาพนิ่งราว 0.8 วินาที ระบบถ่าย 3 ภาพ เรียงตามความคม แล้วส่ง `POST /auth/id-card` (multipart `file` 1 ถึง 3 ภาพ) ไม่มีปุ่มสแกนและไม่ต้องกรอกฟอร์ม

การสแกนยังไม่ใช่การเข้าสู่ระบบ: `POST /auth/id-card` คืนข้อมูลที่อ่านได้ (`card.card_no`, `full_name`, `full_name_en`), `existing` (มีบัญชีแล้วหรือยัง) และ `scan_token` หน้าเว็บแสดง modal "ข้อมูลนี้เป็นของคุณใช่ไหม" เมื่อผู้ใช้กด "ใช่" จึงเรียก `POST /auth/id-card/confirm` `{"scan_token"}` เพื่อลงทะเบียนหรือเข้าสู่ระบบ ถ้ากด "ไม่ใช่ สแกนใหม่" กล้องเริ่มสแกนใหม่และไม่มีบัญชีถูกสร้าง `scan_token` เข้ารหัส AES-GCM (เบราว์เซอร์อ่านหรือแก้ไม่ได้) และหมดอายุใน 5 นาที

- API ส่งแต่ละภาพไป `ocr/` ซึ่งใช้ [OpenThai2.2-OCR-Text](https://huggingface.co/iapp/OpenThai2.2-OCR-Text-20261127) (รันบน CPU) แล้วแยกเลข 13 หลักและชื่อไทย/อังกฤษด้วย `ocr/card_parser.py` (สเปก `card-ocr-camera-portable-spec.md` ข้อ 6.1, 6.3, 6.5)
- รับเลขเมื่อ checksum ถูก และอ่านได้ "มั่นใจ" หรือได้เลขเดียวกันจาก 2 ภาพ ไม่รับใบขับขี่ บัตรธนาคาร บัตรนักเรียน และบัตรต่างด้าว (ยังไม่รองรับในขั้นนี้)
- ครั้งแรกที่สแกนเป็นการลงทะเบียน ครั้งต่อไปเป็นการเข้าสู่ระบบ ระบบหาผู้ใช้จาก HMAC ของเลขบัตร
- เลขบัตรเก็บ 2 แบบ: `national_id_hmac` (ค้นหา) และ `national_id_enc` (AES-GCM ใช้เติมช่องเลขบัตรในแบบฟอร์ม) ไม่เก็บเลขจริงและไม่เก็บภาพบัตร หน้าเว็บได้แค่เลขที่ปิดไว้ `x-xxxx-xxxxx-56-3`
- ตั้ง `NATIONAL_ID_SECRET` ใน `backend/.env` (ถ้าไม่ตั้งจะใช้ `JWT_SECRET` แทนและเขียนเตือนใน log) **ห้ามเปลี่ยนค่านี้หลังมีผู้ใช้** ไม่อย่างนั้นสแกนบัตรเดิมจะเป็นบัญชีใหม่และเปิดเลขบัตรเดิมไม่ได้
- `OCR_URL` ค่าเริ่มต้น `http://127.0.0.1:8090` · `OCR_DEBUG=1` ใน environment ของ `ocr/` พิมพ์ข้อความที่อ่านได้ลง log (มีข้อมูลบนบัตร ห้ามเปิดบนเครื่องจริง)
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
- **เวลาตอบ**: วัดบนเครื่องนี้กับ `qwen2.5:7b` token แรกมาใน 1.5 ถึง 5 วินาที (คำถามเรื่องบริการรัฐที่แนบคู่มือ 5 รายการใช้ 4.3 ถึง 5.0 วินาที) ยังไม่ได้วัดกับ `qwen3.5:9b`
- **ข้อมูล CCTV** ตอนนี้มีเฉพาะตัวอย่างที่ส่งด้วย `contracts/examples/cctv-observation.json` จนกว่าทีม CCTV AI จะส่งข้อมูลจริง
- **Docker image ของ API**: `docker compose up` สร้าง image จาก `backend/Dockerfile` ซึ่งต้องโหลด Go modules จากอินเทอร์เน็ต บนเครื่องนี้ container ต่อ `proxy.golang.org` ไม่ได้ ให้ใช้ `make dev` (รัน API บนเครื่องโดยตรง) ไปก่อน

## ส่งข้อมูล CCTV ตัวอย่าง

```bash
curl -X POST http://localhost:8080/api/v1/cctv/observations \
  -H "Content-Type: application/json" -H "X-API-Key: <CCTV_API_KEY>" \
  --data @contracts/examples/cctv-observation.json
```

## เทสต์

```bash
cd backend && go vet ./... && go test ./internal/...
# เทสต์ store กับ PostgreSQL จริง (ใช้ฐานข้อมูลแยก ไม่ปนข้อมูลสาธิต)
docker compose exec postgres createdb -U thaione thaione_test
cd backend && TEST_DATABASE_URL='postgres://thaione:thaione@localhost:5432/thaione_test?sslmode=disable' go test ./internal/store/
```

API contract สำหรับทีม Web, Kiosk และ CCTV อยู่ที่ `contracts/openapi.yaml` และ `contracts/README.md`
