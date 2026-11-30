# Dependencies

## External
| Dependency | ใช้โดย | ประเภท | ความเสี่ยง |
|---|---|---|---|
| three@0.187.0 (cdn.jsdelivr.net) | Hero WebGL Background, Buddy 3D Mascot | runtime, CDN | ต้องต่อเน็ต; โหลดไม่ได้ → fallback CSS/SVG |
| Google Fonts | Landing Sections | runtime, CDN | ต้องต่อเน็ต; fallback system-ui |
| ElevenLabs API | ElevenLabs TTS Tool | build-time | ต้องใช้ API key และเครดิต |
| Web Speech API (Chrome) | Buddy Chat Engine | browser | ใช้ได้บางเบราว์เซอร์; recognition ส่งเสียงไปบริการของเบราว์เซอร์ |
| Python 3 stdlib | ElevenLabs TTS Tool | build-time | ไม่มี third-party package |

ไม่มี manifest (`package.json`, `requirements.txt`, `go.mod`) จึงไม่มี lockfile หรือ version pinning นอกจาก URL ของ Three.js

## Internal
```
index.html ──> tokens.css
index.html ──> assets/voice/voices.js ──> assets/voice/*.mp3
index.html ──> assets/*.jpg, *.webp
tools/elevenlabs_tts.py ──reads──> index.html (ส่วน "/* น้องวัน · chat engine")
tools/elevenlabs_tts.py ──writes──> assets/voice/voices.js, *.mp3
tools/elevenlabs_tts.py ──reads──> ../.env (ELEVENLABS_API_KEY)
Buddy Chat Engine ──buddy:state──> Buddy 3D Mascot
Page script ──thaione:motion──> Hero WebGL Background
Buddy Chat Engine knowledge ──อ้างอิง──> research/onegov/01-identity-registration.md
```

ไม่พบ circular dependency ระหว่างไฟล์ ข้อควรระวัง: TTS tool ผูกกับข้อความคอมเมนต์และรูปแบบ `lead: '...'`, `say('...')`, `speak('...')` ใน `index.html`
