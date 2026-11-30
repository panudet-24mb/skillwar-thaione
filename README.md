# ThaiOne

ต้นแบบแนวคิด (concept) ของ ThaiOne: ตัวกลาง AI ระหว่างประชาชน ชาวต่างชาติ ธุรกิจ และหน่วยงานรัฐ
ถามเรื่องทั่วไป ทำเอกสาร ยืนยันตัวตนด้วย ThaID / NDID และใช้ตู้บริการ ThaiOne ได้ในที่เดียว

> ยังไม่ใช่เว็บไซต์ทางราชการ ข้อมูลบริการ ป้ายสถานะ และหน่วยงานในหน้าเว็บเป็นตัวอย่าง

## ดูหน้าเว็บ

เปิด `mockup/index.html` ในเบราว์เซอร์ (Chrome แนะนำ) ต้องต่ออินเทอร์เน็ตเพื่อโหลดฟอนต์และ Three.js

## โครงสร้าง

| โฟลเดอร์ | เนื้อหา |
|---|---|
| `mockup/` | หน้าเว็บต้นแบบ (`index.html` + `tokens.css`) มีพื้นหลัง Three.js และมาสคอต 3D "น้องวัน" ที่แชทและพูดได้ด้วยเสียง ElevenLabs (มุมขวาล่าง; สร้างเสียงใหม่ด้วย `mockup/tools/elevenlabs_tts.py` และใส่ `ELEVENLABS_API_KEY` ใน `.env`), เวอร์ชันก่อนหน้า (`index.v*.html`), รายงานตรวจ UI (`reviews/`) |
| `mockup/assets/` | ภาพประกอบที่สร้างด้วย ChatGPT (GPT Image) ดู `CREDITS.md` |
| `research/thaione/` | แผนภาพใหญ่ (`PLAN.md`) และข้อเท็จจริงพร้อมแหล่งอ้างอิง (`facts.md`) |
| `research/onegov/` | research บริการภาครัฐไทย แยกตามหมวด และชุดข้อมูลคู่มือสำหรับประชาชน (ก.พ.ร., data.go.th) |
| `research/forms/` | แบบฟอร์มราชการที่จะให้ AI ช่วยกรอก: เงื่อนไข ช่องทางยื่น และสิ่งที่ยังต้องหา |
| `design-system.md` | ระบบดีไซน์ "Bright Civic" ของ ThaiOne (สี ฟอนต์ components motion 3D มาสคอต และ `tokens.css`/Tailwind) สำหรับนำไปใช้กับโปรเจกต์อื่น |
| `design.md` | playbook อ้างอิงแนวทาง landing page |
| `.kiro/`, `aidlc/`, `AGENTS.md` | การตั้งค่า Kiro และ AI-DLC |
