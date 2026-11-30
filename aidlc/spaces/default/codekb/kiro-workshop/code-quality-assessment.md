# Code Quality Assessment

## สรุป
| ด้าน | ระดับ | หลักฐาน |
|---|---|---|
| Naming clarity | fair | ชื่อ helper สั้นมาก (`S`, `A`, `P`, `vt`, `q`) แต่มีคอมเมนต์กำกับ |
| Function size | fair | ส่วนใหญ่สั้น; `startMascot` และ `start` ยาวหลายร้อยบรรทัด |
| Error handling | good | fallback ครบ: ไม่มี WebGL2/โหลด CDN ไม่ได้/ไม่มี Web Speech/เล่นเสียงไม่ได้; Python exit พร้อมข้อความ |
| Test presence | poor | ไม่มีเทสต์ |
| Duplication | fair | `esc`, `badge`, `ST`, `icon`, `wait` ซ้ำในสองสคริปต์; ฟังก์ชันอ่านสีจาก canvas ซ้ำในสองฉาก 3D |
| Dead code | fair | เวอร์ชันเก่า `index.v1-v4.html`, `tokens.v2/v4.css` |

## Testing
ไม่มีโฟลเดอร์เทสต์ ไม่มี framework ไม่มี coverage config

## Linting และ CI/CD
ไม่มี lint/format config และไม่มี pipeline

## Accessibility และ UX (จุดแข็ง)
skip link, `aria-live`, roles (tablist, dialog, log), ปุ่มขนาดตัวอักษร, `prefers-reduced-motion` ทุก animation, ขนาดแตะ 44px, contrast วัดไว้ใน `tokens.css`; มีรายงานรีวิวใน `mockup/reviews/`

## Security
- ข้อความผู้ใช้ escape ก่อนใส่ `innerHTML`
- API key อยู่ใน `.env` ที่ git-ignore และใช้เฉพาะ build-time
- ลิงก์ภายนอกใช้ `rel="noopener"`

## Technical Debt
1. ไฟล์เดียว 1,816 บรรทัดรวม CSS, markup, สคริปต์ 4 ชุด
2. ข้อมูลบริการและคำตอบฮาร์ดโค้ดใน JS; ต้องย้ายเป็น API ของ Go backend
3. ตอบด้วย keyword/regex ไม่ใช่ intent/RAG; ทุกคำตอบป้าย "ยังไม่ตรวจกับหน่วยงาน"
4. TTS tool ดึงประโยคด้วย regex บน HTML จะพังเมื่อย้ายไป Next.js
5. พึ่ง CDN; ไม่มี version lock นอกจาก URL
6. ไม่มี TODO/FIXME ในโค้ด
