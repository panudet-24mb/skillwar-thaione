# Technology Stack

## ปัจจุบัน
| ชั้น | เทคโนโลยี | เวอร์ชัน | ที่มา |
|---|---|---|---|
| Markup/Style | HTML5, CSS (OKLCH, custom properties, View Transitions, clip-path) | - | `mockup/index.html`, `mockup/tokens.css` |
| Script | JavaScript ES2020+ (IIFE + ES module, Intl.Segmenter) | - | `mockup/index.html` |
| 3D | Three.js (WebGL2, ShaderMaterial, MeshPhysicalMaterial) | 0.187.0 (jsDelivr ESM) | `mockup/index.html` module script |
| Fonts | Anuphan 500-700, IBM Plex Sans Thai Looped 400-700, IBM Plex Mono 500 | Google Fonts | `<link>` ใน head |
| Voice out | ElevenLabs TTS (eleven_v3, voice Jessica), Web Speech speechSynthesis (fallback) | - | `voices.js`, buddy script |
| Voice in | Web Speech SpeechRecognition (th-TH, Chrome) | - | buddy script |
| Tooling | Python 3 stdlib | 3.x | `mockup/tools/elevenlabs_tts.py` |
| Images | GPT Image (ChatGPT) jpg + webp 640/1200 | - | `mockup/assets/CREDITS.md` |
| Data | CSV คู่มือประชาชน ก.พ.ร. | แก้ไขล่าสุดรายแถว | `research/onegov/data/` |

ไม่มี package manager, bundler, framework, server runtime หรือ database

## เป้าหมายที่ระบุใน brief (ยังไม่มีในโค้ด)
- Frontend: Next.js (port จาก `mockup/`)
- Core backend: Go
