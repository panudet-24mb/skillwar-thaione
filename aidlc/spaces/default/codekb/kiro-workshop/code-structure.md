# Code Structure

## โครงสร้างโฟลเดอร์ (ส่วนของโปรเจกต์)

```
README.md               ภาพรวมโปรเจกต์
design-system.md        ระบบดีไซน์ Bright Civic (สี ฟอนต์ components motion 3D)
design.md               playbook แนวทาง landing page
.hallmark/log.json      บันทึกการออกแบบแต่ละเวอร์ชัน
mockup/
  index.html            หน้าเว็บหลัก (ปัจจุบัน)
  index.v1..v4*.html    เวอร์ชันก่อนหน้า (OneGov v1-v3, ThaiOne v4)
  tokens.css            design tokens ปัจจุบัน
  tokens.v2.css, tokens.v4.css  tokens เวอร์ชันเก่า
  assets/               ภาพ jpg + webp 640/1200, CREDITS.md, IMAGE_BRIEF.md
  assets/voice/         mp3 28 ไฟล์ + voices.js (generated)
  tools/elevenlabs_tts.py  สร้างเสียงน้องวัน
  reviews/              รายงานรีวิว UI (Markdown)
research/
  thaione/PLAN.md, facts.md   แผนภาพใหญ่และข้อเท็จจริง
  onegov/01..06*.md            research บริการรัฐแยกหมวด
  onegov/data/service-handbook-opdc.csv  คู่มือประชาชน (ก.พ.ร.)
  onegov-feasibility.md
```

## การจัดหมวดไฟล์

| หมวด | ไฟล์ |
|---|---|
| Static/Asset (markup + style) | `mockup/index.html` (บรรทัด 1-680 CSS, 681-1012 markup), `mockup/tokens.css` |
| Controller/Handler (UI logic) | `mockup/index.html` สคริปต์ชุดที่ 1 (บรรทัด 1014-1303) |
| Service (chat engine) | `mockup/index.html` สคริปต์ชุดที่ 3 (บรรทัด 1307-1500) |
| Static/Asset (3D rendering) | `mockup/index.html` module script (บรรทัด 1503-1815) |
| Model/Entity (ข้อมูลฝัง) | `S`, `ANS`, `P`, `LEAD` ในสคริปต์ชุดที่ 1; `A`, `MENU`, `ROUTES` ในสคริปต์ชุดที่ 3 |
| Configuration (generated) | `mockup/assets/voice/voices.js` |
| Utility (build-time tool) | `mockup/tools/elevenlabs_tts.py` |
| Documentation/Data | `research/**`, `design-system.md`, `design.md`, `mockup/reviews/**` |
| Test | ไม่มี |

## สคริปต์ใน `mockup/index.html`
1. **Page script (IIFE)**: ปรับขนาดตัวอักษร, เมนูมือถือ, แคตตาล็อก + filter (View Transitions), `ask()` + `render()`, tabs ผู้ช่วย + autoplay, typewriter placeholder, marquee, who-switch, consent demo, wallet count-up, scroll reveal
2. **`assets/voice/voices.js`**: ตั้ง `window.THAIONE_VOICE`
3. **Buddy chat engine (IIFE)**: `A`, `ROUTES`, `reply()`, `say()`, `speak()`, เปิด/ปิด panel, ไมค์ (SpeechRecognition), ปุ่มเสียง
4. **Module script**: โหลด Three.js, `startMascot(THREE)` และ `start(THREE)` (ริบบิ้น + sparkles ด้วย GLSL shader)

## รูปแบบโค้ด
- IIFE แยก scope, helper สั้น (`esc`, `badge`, `icon`, `wait`, `vt`)
- สร้าง HTML ด้วย template string แล้ว `innerHTML`; ข้อความจากผู้ใช้ผ่าน `esc()`
- Event delegation ที่ `document` ด้วย `data-q`, `data-extra`, `data-remind`, `data-wrong`
- SVG sprite icons (`<use href="#i-...">`)
- ทุก animation เช็ค `prefers-reduced-motion`
