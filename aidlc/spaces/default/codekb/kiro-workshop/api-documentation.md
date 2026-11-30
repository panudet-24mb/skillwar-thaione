# API Documentation

## Backend API ของโปรเจกต์
ไม่มี ระบบยังไม่มี server หรือ HTTP endpoint ของตัวเอง คำตอบทั้งหมดมาจากข้อมูลฝังใน `mockup/index.html`

## External APIs ที่เรียก

### ElevenLabs REST (เรียกจาก `mockup/tools/elevenlabs_tts.py` เท่านั้น ไม่ใช่จาก browser)
| Method | Path | ใช้ทำอะไร |
|---|---|---|
| GET | `https://api.elevenlabs.io/v1/user/subscription` | เช็คเครดิตก่อนสร้างเสียง |
| POST | `https://api.elevenlabs.io/v1/text-to-speech/{voice_id}?output_format=mp3_44100_128` | body `{text, model_id, language_code}` ได้ mp3 |

Auth: header `xi-api-key` จาก env `ELEVENLABS_API_KEY` หรือ `.env` (git-ignored). Error: HTTPError → exit พร้อม `detail`.

### CDN
- `https://cdn.jsdelivr.net/npm/three@0.187.0/+esm` (dynamic import)
- `https://fonts.googleapis.com/css2?...` (Anuphan, IBM Plex Sans Thai Looped, IBM Plex Mono)

### ลิงก์ออกไปบริการรัฐ (ลิงก์ธรรมดา ไม่ใช่ API)
dlt.go.th, dopa.go.th, efiling.rd.go.th, sso.go.th, immigration.go.th, consular.mfa.go.th, info.go.th, data.go.th; เบอร์ `tel:` 1111, 1567, 1300, 191

## Internal contracts (ในหน้าเว็บ)

### CustomEvent
| Event | detail | ผู้ส่ง → ผู้รับ |
|---|---|---|
| `buddy:state` | `idle`, `hover-on`, `hover-off`, `happy`, `wave`, `think`, `talk`, `listen` | Buddy Chat Engine → Buddy 3D Mascot |
| `thaione:motion` | `{ paused: boolean }` | Page script → Hero WebGL Background |

### Global
- `window.THAIONE_VOICE = { provider, voice, model, clips: { "<ข้อความ>": "assets/voice/<hash>.mp3" } }` key คือข้อความพูดแบบตรงตัว

### Data shapes (แนวทางสำหรับ API ของ Go backend ในอนาคต)
- Service catalogue item `S`: `[name, "agency · channel", status(ok|part|visit), sampleQuestion]`
- Answer `ANS`: `{ k: keywords[], s: status, t: title, a: agency, steps: [[step, where]], docs: [], link: [label, url], tel: [label, number] | null, note? , report? }`
- Buddy knowledge `A[key]`: `{ t, s, lead, steps[], docs[], fee, tip?, next?[], en? }`
- Routing `ROUTES`: `[RegExp, handler]` เรียงตามลำดับ ตัวแรกที่คืนค่าชนะ
