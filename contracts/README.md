# ThaiOne Core API contract

สเปกเต็มอยู่ที่ `contracts/openapi.yaml` (OpenAPI 3.1) ทุกทีมเรียก API กลางชุดเดียวกัน

- Base URL ตอนพัฒนา: `http://localhost:8080/api/v1`
- Error ทุกตัวเป็น JSON `{ "code": "...", "message": "..." }` บางตัวมี `field` บอกช่องที่ผิด
- ID เป็น integer ยกเว้น `session_id` ของแชท และ `id` ของแหล่งข้อมูลคู่มือ (UUID)
- เวลาเป็น RFC3339

## ทีม Web และ Kiosk

1. เข้าสู่ระบบ: `POST /auth/login` ส่ง `{"phone":"0812345678","name":"สมชาย"}` ได้ `token` (อายุ 12 ชั่วโมง) แล้วส่ง header `Authorization: Bearer <token>` ทุกครั้ง ไม่มี OTP ใช้สาธิตเท่านั้น
2. ถามผู้ช่วย AI: `POST /chat` ส่ง `{"message":"...","session_id":"..."}` (session_id ไม่ส่งก็ได้ ระบบสร้างให้และคืนใน event `done`) คำตอบเป็น Server-Sent Events ลำดับ `sources` แล้ว `cctv` (ถ้ามี) แล้ว `token` หลายครั้ง แล้ว `form_draft` (ถ้ามี) แล้ว `done` หรือ `error`

   ```js
   const res = await fetch(`${API}/chat`, { method: "POST", headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` }, body: JSON.stringify({ message }) });
   const reader = res.body.getReader(); // แยก event ด้วยบรรทัดว่าง แต่ละ event มี "event: <ชื่อ>" และ "data: <json>"
   ```

   EventSource ใช้ POST ไม่ได้ ให้อ่าน stream จาก `fetch` แบบข้างบน
3. ร่างฟอร์มจากแชท (`form_draft`) ยังไม่ถูกบันทึก ให้ผู้ใช้ตรวจและกดยืนยันเอง แล้วเรียก `POST /submissions` `{"template_id", "data"}` ตามด้วย `POST /requests` `{"submission_id", "service"}`
4. ดูเอกสารสำหรับพิมพ์: เปิด `GET /submissions/{id}/document?token=<token>` ในแท็บใหม่หรือ iframe
5. คำขอของฉัน: `GET /requests`, รายละเอียดพร้อมประวัติสถานะ `GET /requests/{id}`
6. หลังบ้าน (เฉพาะ staff): `GET /admin/requests?status=submitted`, `PATCH /admin/requests/{id}/status` `{"status":"in_review","note":"รับเรื่อง"}` สถานะเดินได้ตามนี้ `submitted` ไป `in_review` ไป `approved` หรือ `rejected` ไป `completed` แบบอื่นได้ 409

## ทีม CCTV AI

ส่ง metadata เท่านั้น ห้ามส่งภาพ ใบหน้า ทะเบียนรถ หรือข้อมูลระบุตัวบุคคล ฟิลด์ที่ไม่อยู่ใน schema ได้ 400 `unknown_field`

```bash
curl -X POST http://localhost:8080/api/v1/cctv/observations \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $CCTV_API_KEY" \
  --data @contracts/examples/cctv-observation.json
```

- `congestion_level` ต้องเป็น `low`, `medium`, `high` หรือ `severe`
- `observed_at` เป็น RFC3339 พร้อม timezone
- ได้ 201 พร้อมข้อมูลที่บันทึก, 401 เมื่อไม่มีหรือ key ผิด, 400 เมื่อข้อมูลผิด
- ข้อมูลล่าสุดของทุกกล้อง: `GET /cctv/observations/latest` ผู้ช่วย AI ใช้ข้อมูลนี้ตอบคำถามเรื่องการจราจรและสถานที่
