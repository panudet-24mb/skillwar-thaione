# Developer Code Scan: kiro-workshop (ThaiOne)

## Developer Code Scan Results

### Scan Coverage
- **Analyzed deeply**:
  - `./` (ทั้ง repo ยกเว้นส่วนที่ระบุใน Left out)
  - `mockup/index.html` (หน้าเว็บหลัก 1,816 บรรทัด: HTML, CSS inline, สคริปต์ 4 ชุด)
  - `mockup/tokens.css`
  - `mockup/tools/elevenlabs_tts.py`
  - `mockup/assets/voice/voices.js`
  - `research/thaione/PLAN.md`
  - `README.md`, `.gitignore` (ส่วนของโปรเจกต์), `.hallmark/log.json`
- **Skimmed only**:
  - `mockup/index.v1.html`, `mockup/index.v2.html`, `mockup/index.v3-onegov.html`, `mockup/index.v4-pastel.html` (เวอร์ชันเก่า)
  - `mockup/tokens.v2.css`, `mockup/tokens.v4.css`
  - `mockup/reviews/` (รายงานรีวิว UI)
  - `mockup/assets/` (ภาพ jpg/webp, mp3 28 ไฟล์, `CREDITS.md`, `IMAGE_BRIEF.md`)
  - `research/onegov/` (research 6 หมวด + `data/service-handbook-opdc.csv`)
  - `research/thaione/facts.md`, `research/onegov-feasibility.md`
  - `design-system.md`, `design.md`
- **Left out**:
  - `.kiro/`, `aidlc/` และส่วน AI-DLC ของ `AGENTS.md` และ `.gitignore` (การติดตั้ง AI-DLC)
  - `.env` (ไฟล์ลับ ถูก ignore)
  - `.git/`

### Packages Found
- mockup — static web prototype — HTML/CSS/JavaScript (ES modules) — หน้า landing + ผู้ช่วยแชท "น้องวัน" ของ ThaiOne
- mockup/tools — script — Python 3 (stdlib) — สร้างไฟล์เสียง ElevenLabs TTS
- research — เอกสาร — Markdown + CSV — ข้อมูลบริการรัฐและแผนธุรกิจ

### Build System
- **Type**: ไม่มี (เปิด `mockup/index.html` ตรงในเบราว์เซอร์)
- **Config Files**: ไม่มี `package.json`, `go.mod`, `tsconfig.json`
- **Build Dependencies**: `index.html` → `tokens.css`, `assets/voice/voices.js` (สร้างโดย `tools/elevenlabs_tts.py`), CDN three@0.187.0, Google Fonts

### APIs Discovered
- ไม่มี backend API ในโค้ด ทุกคำตอบเป็นข้อมูลฝังใน `index.html`
- External: ElevenLabs REST `/v1/user/subscription`, `/v1/text-to-speech/{voice}` (เรียกจาก Python tool เท่านั้น)
- Browser APIs: Web Speech (SpeechRecognition, speechSynthesis), View Transitions, IntersectionObserver, WebGL2

### Frameworks & Libraries
- Three.js — 0.187.0 (jsDelivr ESM) — พื้นหลังริบบิ้น 3D และมาสคอตช้าง 3D
- Google Fonts — Anuphan, IBM Plex Sans Thai Looped, IBM Plex Mono — ตัวอักษร
- ElevenLabs — model eleven_v3, voice Jessica — เสียงพูดของน้องวัน
- Python 3 stdlib (urllib, hashlib, argparse) — TTS tool

### Test Coverage
- **Test Directories**: ไม่มี
- **Test Frameworks**: ไม่มี
- **Coverage Config**: absent

### Code Quality Indicators
- **Linting**: ไม่มี config
- **CI/CD**: ไม่มี pipeline
- **Documentation**: มี `README.md`, `design-system.md` ละเอียด, คอมเมนต์ในโค้ดอธิบายเจตนา motion และ a11y; รายงานรีวิว UI ใน `mockup/reviews/`

### Technical Debt Signals
- ไฟล์เดียว 1,816 บรรทัดรวม CSS, markup และสคริปต์ 4 ชุด (`mockup/index.html`)
- ข้อมูลบริการ (`S`, `ANS`, `A`, `ROUTES`, `P`) ฮาร์ดโค้ดใน JS (`mockup/index.html` ราว 1046-1074, 1086-1117, 1325-1395)
- การจับคู่คำถามด้วย keyword/regex แทน NLU (`ANS.find`, `ROUTES`)
- `tools/elevenlabs_tts.py` ดึงประโยคจาก `index.html` ด้วย regex (`spoken_lines`) จะพังเมื่อย้ายไป Next.js
- เวอร์ชันเก่า `index.v1-v4` และ `tokens.v2/v4.css` ค้างใน repo
- ผูกกับ CDN ภายนอก (Three.js, Google Fonts) ใช้ออฟไลน์ไม่ได้
- ไม่มีเทสต์ ไม่มี lint ไม่มี CI

## Handoff Summary
- **Intent-relevant finding**: ระบบทั้งหมดเป็น static prototype หน้าเดียว (`mockup/index.html`) ไม่มี backend; ส่วนที่ต้องย้ายไป Next.js คือ 10 section, ผู้ช่วยในหน้า (`#answer`), แชท น้องวัน (`#buddy`, บรรทัด 1307-1500), Three.js 2 ฉาก (บรรทัด 1503-1815) และ tokens (`mockup/tokens.css`). ข้อมูลที่ Go backend ต้องรับช่วง: แคตตาล็อกบริการ 27 รายการ (`S`), คำตอบ 8 รายการ (`ANS`), knowledge 10 รายการ (`A`), routing regex 21 กฎ (`ROUTES`) และชุดข้อมูล `research/onegov/data/service-handbook-opdc.csv`
- **Risks / follow-up**: คงข้อความ "ต้นแบบ ไม่ใช่เว็บราชการ" และเส้นแดงใน `research/thaione/PLAN.md` §4 (ไม่ถือรหัสผ่าน ไม่ยื่นแทน ผู้ใช้กดยืนยันเอง); ห้ามส่ง `ELEVENLABS_API_KEY` ไป browser (ปัจจุบันเสียงสร้างล่วงหน้า); TTS tool ต้องเปลี่ยนแหล่งประโยคเมื่อย้าย; คง reduced-motion และ a11y ที่มีอยู่
