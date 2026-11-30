# Component Inventory

### Landing Sections
`mockup/index.html` markup บรรทัด 681-1012: notice, nav (ขนาดตัวอักษร, เมนูมือถือ), hero, story, who, identity + consent, assistant, kiosk, services, community + wallet, partners, promise, faq, footer. ขึ้นกับ Design Tokens.

### Hero Ask Assistant
ฟอร์ม `#askForm`, chips, `#answer`, ฟังก์ชัน `ask()` / `render()` และข้อมูล `ANS` (8 รายการ). รับคำถามจาก chips, การ์ด และ marquee. ปุ่มไมค์ แนบรูป แนบตำแหน่ง ยังไม่เปิดใช้.

### Service Catalogue
ข้อมูล `S` (27 รายการ), `#tiles`, filter radio, `catOf` / `toneOf`, marquee 2 แถว. ส่ง `data-q` เข้า Hero Ask Assistant.

### Assistant Demo Tabs
tablist 4 แท็บ + บทสนทนา `P`, autoplay 6.5 วินาที, คีย์บอร์ดลูกศร/Home/End.

### Audience Switch
`LEAD` 4 กลุ่ม (citizen, foreigner, business, gov) เปลี่ยน lead และ placeholder.

### Consent Demo
ตัวอย่างหน้าขอความยินยอม `#consentBtn` (ไม่มีการส่งจริง).

### Buddy Chat Engine
`mockup/index.html` บรรทัด 1307-1500: `A` (9 หัวข้อ), `ROUTES` (22 กฎ), `say`, `speak`, `reply`, panel dialog, ไมค์ SpeechRecognition th-TH, speechSynthesis fallback. ขึ้นกับ Voice Clips และส่ง event ให้ Buddy 3D Mascot.

### Buddy 3D Mascot
`startMascot(THREE)`: ช้าง "น้องวัน" สร้างจาก primitives, ท่าตามสถานะ, SVG fallback. ขึ้นกับ Three.js และ Design Tokens.

### Hero WebGL Background
`start(THREE)`: ริบบิ้น 3 เส้น + sparkles ด้วย GLSL, หยุดเมื่อนอกจอ/แท็บซ่อน/reduced-motion, CSS blobs เป็น fallback.

### Design Tokens
`mockup/tokens.css`: สี OKLCH, pastel, หมวดบริการ, ฉาก 3D, มาสคอต, สถานะ, ฟอนต์, ระยะ, เงา, motion. อธิบายใน `design-system.md`.

### Voice Clips
`mockup/assets/voice/voices.js` (generated) + mp3 28 ไฟล์.

### ElevenLabs TTS Tool
`mockup/tools/elevenlabs_tts.py`: ดึงประโยคพูดจาก Buddy Chat Engine ด้วย regex, cache ตาม hash, เรียก ElevenLabs, ลบไฟล์ที่ไม่ใช้, เขียน `voices.js`.

### Research Knowledge Base
`research/thaione/`, `research/onegov/` และ `service-handbook-opdc.csv`: ข้อเท็จจริง แผน และชุดข้อมูลคู่มือประชาชนที่เป็นฐานของคำตอบ.
