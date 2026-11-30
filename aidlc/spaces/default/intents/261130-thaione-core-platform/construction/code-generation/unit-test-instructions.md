# Unit Test Instructions: ThaiOne Core Platform

งานนี้ไม่มี Unit (แผน express) คำสั่งด้านล่างจึงครอบคลุมโค้ดที่งานนี้สร้างเท่านั้น คือ `backend/` และ `web/`

## Framework

- Backend: `go test` (Go 1.25) และ `net/http/httptest`
- Frontend: `vitest`

## Run commands

Backend (unit + handler tests; ไม่ต้องมีฐานข้อมูลหรือ Ollama):

```bash
cd backend && go test ./internal/...
```

Backend store tests กับ PostgreSQL จริง (รันเมื่อ `make db` ทำงานอยู่):

```bash
cd backend && TEST_DATABASE_URL=postgres://thaione:thaione@localhost:5432/thaione?sslmode=disable go test ./internal/store/...
```

Frontend:

```bash
cd web && npx vitest run lib
```

## Expected coverage

- Minimal strategy: 1 test ต่อ requirement กลุ่ม FR1 ถึง FR6 และอย่างน้อย 1 happy-path test ต่อ package
- แผน express ไม่มีเกณฑ์ line coverage

## Mocking

- Ollama: `httptest.Server` ที่ตอบเหมือน `/api/chat`
- ฐานข้อมูล: handler tests ใช้ interface ของ store และตัวปลอมในหน่วยความจำ; store tests ใช้ PostgreSQL จริงเมื่อมี `TEST_DATABASE_URL` และข้ามพร้อมเหตุผลเมื่อไม่มี

## Test data

- ใช้ CSV ตัวอย่าง 3 แถวใน `backend/internal/seed/testdata/` (มีแถวที่ `criteria` หลายบรรทัด และแถวที่เสีย)
- เบอร์ทดสอบ `0812345678` (citizen) และ `0899999999` (staff)
