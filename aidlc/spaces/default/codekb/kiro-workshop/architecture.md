# Architecture

## Architecture Analysis

### System Overview
ระบบปัจจุบันเป็น static web prototype หน้าเดียว `mockup/index.html` เปิดตรงในเบราว์เซอร์ ไม่มี server, database หรือ API ของตัวเอง คำตอบทั้งหมดเป็นข้อมูลฝังใน JavaScript เสียงพูดสร้างล่วงหน้าด้วย Python tool แล้วเก็บเป็น mp3

### Architectural Style
Client-only static page (ไม่มี backend) หลักฐาน: ไม่มี `package.json`, `go.mod` หรือ server code; `README.md` ให้เปิด `mockup/index.html` ตรง

### Component Relationships

```mermaid
flowchart LR
  subgraph Browser["mockup/index.html"]
    UI["Landing Sections"]
    ASK["Hero Ask Assistant"]
    CAT["Service Catalogue"]
    TABS["Assistant Demo Tabs"]
    BUDDY["Buddy Chat Engine"]
    MASCOT["Buddy 3D Mascot"]
    HERO3D["Hero WebGL Background"]
  end
  TOK["Design Tokens tokens.css"]
  VOICE["Voice Clips voices.js and mp3"]
  TTS["ElevenLabs TTS Tool"]
  EL["ElevenLabs API"]
  CDN["jsDelivr three 0.187.0"]
  GF["Google Fonts"]
  TOK --> UI
  TOK --> HERO3D
  TOK --> MASCOT
  CAT --> ASK
  BUDDY -->|buddy:state event| MASCOT
  VOICE --> BUDDY
  TTS -->|reads spoken lines| BUDDY
  TTS --> EL
  TTS --> VOICE
  CDN --> HERO3D
  CDN --> MASCOT
  GF --> UI
```

Text fallback: หน้าเว็บมีส่วนหลัก 7 ส่วน ทุกส่วนอ่านสีและขนาดจาก `tokens.css`. แคตตาล็อกบริการและการ์ดในแถบเลื่อนส่งคำถามเข้า Hero Ask Assistant. Buddy Chat Engine ส่ง event `buddy:state` ให้ Buddy 3D Mascot ขยับ และเล่นเสียงจาก `voices.js` + mp3. ElevenLabs TTS Tool อ่านประโยคพูดจาก `index.html` เรียก ElevenLabs API แล้วเขียน mp3 และ `voices.js`. Three.js โหลดจาก jsDelivr ใช้ทั้งพื้นหลัง hero และมาสคอต.

### Data Flow
- ข้อมูลบริการ (`S`), คำตอบ (`ANS`), knowledge แชท (`A`), กฎ routing (`ROUTES`), บทสนทนาตัวอย่าง (`P`) อยู่ในหน่วยความจำ JS เท่านั้น
- ผู้ใช้พิมพ์หรือพูด → จับคู่ keyword/regex → render HTML card (escape ข้อความผู้ใช้ด้วย `esc`)
- สถานะเดียวที่เก็บคือ `sessionStorage.buddyHint` (ไม่ทักซ้ำในเซสชัน)
- ไม่มีข้อมูลส่วนบุคคลออกจากเบราว์เซอร์ ยกเว้น Web Speech recognition ของ Chrome ที่ส่งเสียงไปบริการของเบราว์เซอร์

### Key Design Decisions
- เสียงสร้างล่วงหน้า (pre-rendered) เพื่อไม่ต้องมี API key ใน browser และเล่นจาก `file://` ได้ (`mockup/tools/elevenlabs_tts.py` docstring)
- Three.js lazy-load หลัง first paint, ปิดเมื่อ reduced-motion หรือไม่มี WebGL2, หยุดเมื่ออยู่นอกจอ; CSS blobs และ SVG เป็น fallback
- สื่อสารระหว่างสคริปต์ด้วย CustomEvent (`buddy:state`, `thaione:motion`) แทน shared state
- สีของฉาก 3D อ่านจาก CSS custom properties ผ่าน canvas 1px ทำให้ tokens เป็นแหล่งเดียว

### Improvement Opportunities
- แยกเป็น Next.js components ตาม section และย้าย data (`S`, `ANS`, `A`, `ROUTES`) ไปเป็น API ของ Go backend
- แทน keyword matching ด้วย Intent & Routing + RAG ตาม `research/thaione/PLAN.md` §5
- ย้าย Three.js เป็น npm dependency และโหลดแบบ dynamic client-only
- เปลี่ยนแหล่งประโยคของ TTS tool จาก regex บน HTML เป็นไฟล์ข้อมูลหรือ API

## Interaction Diagrams

### ถามคำถามใน hero หรือกดการ์ดบริการ

```mermaid
sequenceDiagram
  actor User
  participant Tile as Service Catalogue
  participant Ask as Hero Ask Assistant
  participant Box as Answer Region
  User->>Tile: กดการ์ดบริการ (data-q)
  Tile->>Ask: ask(text)
  Ask->>Ask: ANS.find ตาม keyword
  alt พบคำตอบ
    Ask->>Box: render ขั้นตอน เอกสาร ลิงก์ เบอร์ แหล่งข้อมูล
  else แจ้งปัญหา
    Ask->>Box: render การ์ดแจ้งปัญหา แนบรูปและตำแหน่ง
  else ไม่พบ
    Ask->>Box: render ทางเลือก info.go.th และ 1111
  end
  Box-->>User: โฟกัสหัวข้อคำตอบ
```

Text fallback: ผู้ใช้กดการ์ดหรือส่งฟอร์ม → `ask()` หา ANS ตาม keyword → แสดงคำตอบ, การ์ดแจ้งปัญหา หรือคำตอบสำรอง → เลื่อนและโฟกัสคำตอบ

### คุยกับน้องวันด้วยเสียง

```mermaid
sequenceDiagram
  actor User
  participant Chat as Buddy Chat Engine
  participant SR as Web Speech Recognition
  participant M as Buddy 3D Mascot
  participant V as Voice Clips
  User->>Chat: กดไมค์
  Chat->>SR: start th-TH
  Chat->>M: buddy:state listen
  SR-->>Chat: transcript
  Chat->>M: buddy:state think
  Chat->>Chat: ROUTES regex เลือกคำตอบ
  Chat-->>User: ข้อความ และการ์ดขั้นตอน
  Chat->>V: หา clip ตามข้อความ
  alt มี clip
    V-->>User: เล่น mp3
  else ไม่มี clip
    Chat-->>User: speechSynthesis หรือ mime talk
  end
  Chat->>M: buddy:state talk แล้ว idle
```

Text fallback: กดไมค์ → Web Speech ฟังภาษาไทย → มาสคอตเข้าโหมด listen → ได้ข้อความ → think → ROUTES เลือกคำตอบ → แสดงการ์ด → เล่น mp3 ที่สร้างไว้ หรือใช้ speechSynthesis → มาสคอต talk แล้วกลับ idle
