# ThaiOne Core API contract

สเปกเต็มอยู่ที่ `contracts/openapi.yaml` (OpenAPI 3.1) ทุกทีมเรียก API กลางชุดเดียวกัน

- Base URL ตอนพัฒนา: `http://localhost:8080/api/v1`
- Error ทุกตัวเป็น JSON `{ "code": "...", "message": "..." }` บางตัวมี `field` บอกช่องที่ผิด
- ID เป็น integer ยกเว้น `session_id` ของแชท และ `id` ของแหล่งข้อมูลคู่มือ (UUID)
- เวลาเป็น RFC3339

## ทีม Web และ Kiosk

1. เข้าสู่ระบบ: `POST /auth/login` ส่ง `{"phone":"0812345678","name":"สมชาย"}` ได้ `token` (อายุ 12 ชั่วโมง) แล้วส่ง header `Authorization: Bearer <token>` ทุกครั้ง ไม่มี OTP ใช้สาธิตเท่านั้น
2. ถามผู้ช่วย AI: `POST /chat` ส่ง `{"message":"...","session_id":"..."}` (session_id ไม่ส่งก็ได้ ระบบสร้างให้และคืนใน event `done`) คำตอบเป็น Server-Sent Events ลำดับ `trace` (หลายครั้ง) แล้ว `sources` แล้ว `cctv` (ถ้าถามเรื่องจราจร) แล้ว `flood` (ถ้าถามเรื่องน้ำ) แล้ว `token` หลายครั้ง แล้ว `form_draft` (ถ้ามี) แล้ว `done` หรือ `error` ส่วน `trace` ของขั้น generate มาก่อนและหลัง `token`

   ```js
   const res = await fetch(`${API}/chat`, { method: "POST", headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` }, body: JSON.stringify({ message }) });
   const reader = res.body.getReader(); // แยก event ด้วยบรรทัดว่าง แต่ละ event มี "event: <ชื่อ>" และ "data: <json>"
   ```

   EventSource ใช้ POST ไม่ได้ ให้อ่าน stream จาก `fetch` แบบข้างบน

   ผู้ช่วยทำงาน 3 ขั้น และบอกทุกขั้นผ่าน event `trace` `{"step":"classify"|"retrieve"|"generate","status":"start"|"done"|"error","detail":"...","ms":123,"data":{...}}`
   - **classify**: จำแนกเจตนา (`gov_service`, `traffic`, `flood`, `form`, `general`) และสถานที่ ด้วย keyword ก่อน ถ้าไม่มั่นใจจึงถามโมเดล (`detail` ลงท้าย `(keyword)`, `(model)` หรือ `(fallback)`)
   - **retrieve**: ค้นตามเจตนา คู่มือประชาชน, กล้องจาก cctv-ai สูงสุด 2 ตัว พร้อมให้ qwen3.5 วิเคราะห์ภาพล่าสุด, observation ใน DB, flood-watch และสถานีวัดน้ำ, รายการแบบฟอร์ม
   - **generate**: ตอบจากข้อมูลที่ค้นได้ มี tools ของแบบฟอร์ม และของ cctv-ai (`search_cameras`, `get_camera_context`, `get_water_levels`, `get_water_station_context`, `flood_watch`) สำหรับถามต่อ `data.first_token_ms` คือเวลาถึง token แรกของขั้นนี้

   event `cctv`: `{"observations":[...],"cameras":[{"key","name_th","location","lat","lng","frame_url","captured_at","stale","assessment":{"congestion_level","vehicle_estimate","standing_water","summary"}}]}` แสดงภาพด้วย `<img src={API_ORIGIN + frame_url}>` ถ้า cctv-ai ไม่พร้อม `cameras` ว่าง และคำตอบใช้ `observations` แทน
   event `flood`: `{"stations":[{"code","name_th","flood_level":"normal"|"warning"|"critical"|"unknown","level_m","warning_m","critical_m","measured_at"}]}`
3. ร่างฟอร์มจากแชท (`form_draft`) ยังไม่ถูกบันทึก ให้ผู้ใช้ตรวจและกดยืนยันเอง แล้วเรียก `POST /submissions` `{"template_id", "data"}` ตามด้วย `POST /requests` `{"submission_id", "service"}`
4. ดูเอกสารสำหรับพิมพ์: เปิด `GET /submissions/{id}/document?token=<token>` ในแท็บใหม่หรือ iframe
5. คำขอของฉัน: `GET /requests`, รายละเอียดพร้อมประวัติสถานะ `GET /requests/{id}`
6. หลังบ้าน (เฉพาะ staff): `GET /admin/requests?status=submitted`, `PATCH /admin/requests/{id}/status` `{"status":"in_review","note":"รับเรื่อง"}` สถานะเดินได้ตามนี้ `submitted` ไป `in_review` ไป `approved` หรือ `rejected` ไป `completed` แบบอื่นได้ 409
7. แจ้งเตือน: `GET /alerts` (มี token ได้ของฉันและสาธารณะ ไม่มี token ได้เฉพาะสาธารณะ) คืน `{"items":[{"id","kind":"traffic"|"flood","place","level","message","camera_key","frame_url","observed_at","created_at","read","public"}]}` เรียกทุก 30 วินาทีแล้วแสดง toast ของ id ใหม่
   - ติดตามสถานที่: `POST /alerts/subscriptions` `{"place":"อโศก"}` ได้ 201 `{"id","place","camera_key","created_at"}` หรือ 404 `camera_not_found` เมื่อไม่มีกล้องของที่นั้น
   - `GET /alerts/subscriptions`, `DELETE /alerts/subscriptions/{id}` (204), `POST /alerts/{id}/read`
   - ระบบตรวจทุก `ALERT_INTERVAL` (3 นาที) สถานที่ที่มีคนติดตามและถึงระดับ `high` หรือ `severe` ได้ข้อความเช่น "ตอนนี้อโศกรถติดนะ (กล้อง TF-RW-03 อโศก-เพชร 13:05)" สถานีวัดน้ำระดับ `warning` หรือ `critical` เป็นแจ้งเตือนสาธารณะ ไม่ส่งซ้ำที่เดิมระดับเดิมภายใน 30 นาที เจ้าหน้าที่สั่งตรวจทันทีได้ที่ `GET /admin/alerts/run`
8. ภาพกล้อง: `GET /cctv/frames/{key}` คืน JPEG ล่าสุด (proxy จาก cctv-ai, cache 30 วินาที)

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
- ข้อมูลล่าสุดของทุกกล้อง: `GET /cctv/observations/latest` ผู้ช่วย AI ใช้ข้อมูลนี้ตอบคำถามเรื่องการจราจรและสถานที่ แต่ละแถวมี `source`: `ingest` (ทีม CCTV ส่งมา) หรือ `vision` (core วิเคราะห์ภาพสดจาก cctv-ai เอง)
- observation ระดับ `high` หรือ `severe` ที่ส่งเข้ามา สร้างแจ้งเตือนให้ผู้ที่ติดตามสถานที่ที่ชื่อตรงกับ `location_name` (หรือ `camera_id` ตรงกับกล้องที่ติดตาม)

## service `services/cctv-ai` ของทีม CCTV

core เรียก service นี้ที่ `CCTV_AI_URL` (ค่าเริ่มต้น `http://127.0.0.1:8090`, ส่ง `Authorization: Bearer $CCTV_AI_KEY` เมื่อตั้ง key) ใช้ `GET /v1/cameras`, `POST /v1/tools/call`, `GET /v1/tools`, `GET /v1/flood-watch`, `GET /v1/water-stations`, `GET /v1/cameras/{key}/frame?format=jpeg` และ `GET /healthz` ถ้า service ไม่พร้อม แชทยังตอบได้จาก observation ใน DB และบอกผู้ใช้ว่ากล้องสดใช้งานไม่ได้ ส่วน `/health` รายงาน `cctv_ai` โดยไม่ทำให้สถานะเป็น degraded
