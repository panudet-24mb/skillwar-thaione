# Spec: กล้องจับภาพบัตร + OCR (บัตรประชาชนไทย / Passport / บัตรต่างด้าว)

> สเปกสำหรับให้ AI agent / dev สร้างระบบ **กล้องจับภาพบัตรอัตโนมัติในเบราว์เซอร์ + OCR อ่านเลขบัตร/ชื่อ** ได้
> ครอบคลุมแค่ 2 ส่วน: (1) กล้อง + หาบัตร/แคปภาพ (2) OCR + แยกข้อมูลจากข้อความ — ไม่ผูกกับระบบใดระบบหนึ่ง
> ผลลัพธ์สุดท้ายคือ JSON `{card_type, card_no, full_name, full_name_en, ...}` เอาไปใช้ต่อได้ตามแอปของคุณ
> ทุกตัวเลข (threshold) **ปรับจากการทดสอบกล้องจริงแล้ว** — เริ่มจากค่านี้ แล้วค่อยจูน

---

## 1. ภาพรวมสถาปัตยกรรม

```
[เบราว์เซอร์]                                           [server]
 กล้อง (getUserMedia 1920×1080)
   │ ทุก 100 ms
   ▼
 OpenCV.js (WASM, ในเครื่อง) หา "สี่เหลี่ยมสัดส่วนบัตร"
   │ เห็นบัตรอยู่ที่เดิม ~1 วิ + ไม่มีแสงสะท้อน
   ▼
 แคปชุด 3 ภาพ (ห่าง 120 ms) → ดัดบัตรให้ตรง (perspective warp) กว้าง 1400px
   │ เรียงตามความคม (Laplacian variance) ทิ้งภาพเบลอ
   ▼
 POST multipart (file=card.jpg, card_type=AUTO) ──────► OCR service (Python)
                                                                          │ prepare_ocr_messages (typhoon-ocr)
                                                                          │ → Typhoon OCR (VLM, OpenAI-compatible API)
                                                                          │ ← Markdown/HTML
                                                                          │ → ล้างเป็นบรรทัดข้อความ
                                                                          │ → card_parser: ประเภท / เลข / ชื่อ / ความมั่นใจ
 ◄──────────────────────────────────────── JSON {card_type, card_no, card_no_sure, full_name, full_name_en, ...}
   │ ยืนยันเลข (sure หรืออ่านได้เลขเดียวกัน ≥2 ภาพ) + โหวตชื่อจากหลายภาพ
   ▼
 ส่งผลให้แอปใช้งานต่อ
```

หลักคิดสำคัญ 5 ข้อ:
1. **กรองในเครื่องก่อน ส่ง OCR ทีหลัง** — OCR (VLM) แพงและมี rate limit; OpenCV ตัดสินว่า "มีบัตรจริงไหม" ก่อน หน้าคน/โทรศัพท์/ฉากว่างไม่ส่ง
2. **ส่งเฉพาะตัวบัตรที่ดัดตรงแล้ว** — ตัวหนังสือใหญ่ ไม่มีพื้นหลัง OCR แม่นขึ้นมาก
3. **ไม่เชื่อผลภาพเดียว** — แคปชุด, เลขที่ไม่มั่นใจต้องอ่านซ้ำได้ตรงกัน, ชื่อใช้โหวต
4. **ใช้ checksum เป็นด่านสุดท้าย** — เลข 13 หลักไทยและ MRZ มี check digit; อ่านผิดตัวเดียว = ไม่รับ (ดีกว่าได้เลขผิดไปใช้)
5. **ไม่ต้องให้ผู้ใช้เลือกประเภทบัตร** — แยกจากข้อความบนบัตรเอง (`card_type=AUTO`)

---

## 2. กล้อง (เบราว์เซอร์)

### 2.1 เปิดกล้อง
```ts
navigator.mediaDevices.getUserMedia({
  video: { facingMode: 'environment', width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30 } },
  audio: false,
})
```
- ต้องเปิดผ่าน **https หรือ localhost** ไม่งั้น `navigator.mediaDevices` เป็น undefined → แสดงข้อความแจ้ง
- `<video playsInline muted className="object-cover">` (iOS ต้อง `playsInline`)

### 2.2 จูนกล้อง (webcam หลายตัวโฟกัสครั้งเดียว → บัตรที่ยกมาใกล้เบลอ)
```ts
const caps = track.getCapabilities?.() as any
const advanced = ['focusMode', 'exposureMode', 'whiteBalanceMode']
  .filter(k => Array.isArray(caps?.[k]) && caps[k].includes('continuous'))
  .map(k => ({ [k]: 'continuous' }))
if (advanced.length) track.applyConstraints({ advanced }).catch(() => {})
```

### 2.3 เปิดกล้องทิ้งไว้นาน ๆ — ต่อกล้องใหม่เอง
- `track 'ended'` (ถอดสาย USB/โปรแกรมอื่นแย่ง) → แสดง "กล้องหลุด — กำลังเชื่อมต่อใหม่…" แล้วเปิดใหม่ทุก **3 วิ**
- **ภาพค้าง** (เครื่องตื่นจาก sleep: track ไม่จบแต่ไม่มีเฟรมใหม่) → นับเฟรมจริงด้วย `video.requestVideoFrameCallback` (fallback `getVideoPlaybackQuality().totalVideoFrames`) ทุก 1 วิ; ไม่เพิ่มเกิน **5 วิ** → เปิดใหม่
  - ⚠️ ห้ามใช้ `video.currentTime` วัด — ของสตรีมกล้องเดินต่อเองแม้ไม่มีภาพใหม่
  - ข้ามตอน `document.hidden`
- ตอน error ให้ **ทับ overlay บน `<video>` ไม่ถอด element ออก** → ต่อใหม่ได้ทันที
- **Screen Wake Lock** (`navigator.wakeLock.request('screen')`) + ขอใหม่ใน `visibilitychange` (เบราว์เซอร์ปล่อย lock เองเมื่อสลับแท็บ)

### 2.4 UI บนภาพกล้อง
- กรอบแนะนำ (เส้นประขาว) สัดส่วนบัตร 85.6:54 กว้าง 70% + เงามืดรอบนอก `box-shadow: 0 0 0 9999px rgba(0,0,0,.35)` — **เป็นแค่คำแนะนำ** ระบบหาบัตรทั้งภาพ
- กรอบเปลี่ยนสี: ขาวประ = รอ · เหลือง = เห็นบัตร กำลังจับ · เขียว = แคปแล้ว/กำลังอ่าน
- วาด **polygon ขอบบัตรที่ OpenCV เห็น** ทับวิดีโอ: `<svg viewBox="0 0 {detectW} {detectH}" preserveAspectRatio="xMidYMid slice">` — `slice` ตรงกับ `object-cover` ของ video พิกัดจึงตรงกัน
- ตอนกำลังอ่าน → **แช่ภาพที่แคปไว้** (`<img>` ทับวิดีโอ) + ป้าย "แคปภาพแล้ว · เอาบัตรออกได้" — ผู้ใช้ไม่ต้องถือรอ OCR
- แถบความคืบหน้า "ถือนิ่ง" 0–100% ใต้กล้อง

---

## 3. หาบัตรในเฟรมด้วย OpenCV.js

### 3.1 โหลด OpenCV (กับดักสำคัญ)
- package: `@techstark/opencv-js` (Apache-2.0, WASM ~10 MB) — **dynamic `import()` เฉพาะหน้าสแกน**
- ⚠️ **ห้าม `await import('@techstark/opencv-js')` ตรง ๆ** — โมดูล Emscripten มี `.then` ของตัวเอง → Promise จะ "รอ" มันวนไม่รู้จบ (CPU 100% หน้าค้าง) ต้องห่อกล่อง:

```ts
// opencv-box.ts
import cv from '@techstark/opencv-js'
export const opencvBox = { cv: cv as unknown }

// card-detect.ts
let cvPromise: Promise<{ cv: any }> | null = null
export async function loadOpenCv() {
  if (!cvPromise) {
    cvPromise = import('./opencv-box').then(({ opencvBox }) => new Promise(resolve => {
      const mod: any = opencvBox.cv
      const done = (ready: any) => { delete ready.then; resolve({ cv: ready }) }
      if (mod.Mat) return done(mod)
      mod.then(done)             // เรียก .then ของโมดูลเอง (ทำงานเมื่อ WASM พร้อม)
    }))
    cvPromise.catch(() => { cvPromise = null })
  }
  return (await cvPromise).cv
}
```
- ⚠️ **หน่วยความจำ**: OpenCV.js ไม่มี GC — ทุก `new cv.Mat()` / `MatVector.get(i)` ต้อง `.delete()` ใน `finally` ไม่งั้นรั่ว ~0.7 MB/รอบ → 2–3 นาทีเต็ม 1 GB แล้ว error เป็น "ตัวเลข"
- ระหว่าง OpenCV ยังโหลดไม่เสร็จ → **ไม่แคปอะไรเลย** (แสดง "กำลังเตรียมระบบสแกนบัตร…") ไม่มี fallback ที่แคปของที่ไม่ใช่บัตร
- `detect()` ห่อ try/catch: error → ถือว่า "ไม่เจอบัตร" รอบนั้น, `console.warn` ครั้งเดียว

### 3.2 Pipeline หาบัตร (ทุก 100 ms, ~25 ms/ครั้ง)
1. ย่อเฟรมเหลือกว้าง **640 px** (canvas `willReadFrequently: true`, ใช้ซ้ำ)
2. `GaussianBlur 5×5`
3. **Canny แยกทีละช่องสี R/G/B แล้ว OR รวม** — บัตรประชาชนสีฟ้าอ่อนบนผนังเทา ภาพขาวดำต่างกันแค่ ~12 ระดับ (ขอบหาย) แต่ช่องแดงต่าง ~35
4. `HoughLinesP(edges, 1, π/180, thr=80, minLen=8% ของด้านสั้นภาพ, gap=5)` → เส้นตรงยาว (ตัวหนังสือบนบัตรเป็นเส้นสั้น จึงไม่นับ)
5. ลอง 3 วิธีตามลำดับ เจออันไหนก่อนใช้อันนั้น:

| ลำดับ | วิธี | หลักการ | เกณฑ์ |
|---|---|---|---|
| 1 | `lines` | เส้นแนวนอน 2 × แนวตั้ง 2 (เอียงได้ ±35°) → จุดตัด 4 มุม | top 12 เส้นยาวสุดต่อกลุ่ม · ระยะห่างคู่ ≥ 8% · แต่ละด้านมีขอบจริงทับ ≥ 30% · รวม 4 ด้าน ≥ 2.4 · **ไม่มีเส้นยาว (≥60% ของด้าน) พาดกลางสี่เหลี่ยม** (= จับคู่ขอบบัตรกับขอบโต๊ะ ใหญ่เกินบัตร) · score = coverage รวม + areaRatio |
| 2 | `parallel` | คนถือมักจับปลายซ้าย/ขวา → ขอบสั้นมองไม่เห็น ใช้แค่ **ขอบยาวคู่ขนาน**: รวมท่อนเส้น collinear (มุม < 3°, ห่าง < 3px) → (ความยาวที่เห็นรวม ÷ ระยะห่าง) = สัดส่วนบัตร | มุมต่าง < 4° · แต่ละเส้นเห็น ≥ 60% ของความยาว · ซ้อนกัน ≥ 60% · ไม่มีเส้นขนานพาดกลาง |
| 3 | `contour` | สำรอง: Canny (20/60) แยกสี → `MORPH_CLOSE 7×7` + `dilate 3×3` → `findContours(RETR_LIST)` → `approxPolyDP(0.02·arcLength)` 4 มุม convex · ไม่ใช่ 4 มุม (นิ้วบังมุม) → `minAreaRect` ถ้า contour เต็มสี่เหลี่ยม ≥ 80% | `RETR_LIST` (ไม่ใช่ EXTERNAL) เพราะขอบบัตรที่ชนแขน/โต๊ะ เส้นรอบในยังเป็นบัตร |

เกณฑ์ร่วมทุกวิธี:
- **สัดส่วน กว้าง/ยาว**: บัตร ID-1 = 1.586, หน้าข้อมูล passport (ID-3) = 1.42 → ช่วงรับ `AUTO = [1.25, 1.8]` (บัตรอย่างเดียว `[1.4, 1.8]`, passport `[1.25, 1.6]`) — **แคบพอตัดโทรศัพท์ (~2.0–2.2)**
- พื้นที่ 3%–90% ของภาพ (parallel 2%) · มุมอยู่ในภาพ (เผื่อเลยขอบ 3%)
- `orderQuad`: เรียงมุม TL/TR/BR/BL ด้วย `x+y` และ `y−x` แล้ว **หมุนให้ด้านยาวเป็นแนวนอน** (ถือบัตรแนวตั้งได้)
- ผลวัดจริง (65 ภาพถือบัตร): เจอถูก ~45% ต่อภาพ, โทรศัพท์หลุด 1/7, ภาพว่าง 0/7 → **กล้องจริงเจอไม่ทุกเฟรม** ออกแบบ tracking ให้ทนตรงนี้ (ข้อ 4)

### 3.3 วัดคุณภาพบนตัวบัตร
- **แสงสะท้อน (glare)**: warp บัตรเป็น 320px → gray → `threshold 249` → `countNonZero / พื้นที่` ≥ **6%** = มีแสงสะท้อน → ไม่แคป บอก "เอียงบัตรเล็กน้อย หรือขยับให้พ้นแสงไฟ"
  - วัดบน **ตัวบัตรที่ดัดแล้วเท่านั้น** — วัดทั้งภาพไม่ได้ (ผนัง/เสื้อขาวจ้าอยู่แล้ว)
- **ความคม**: variance ของ Laplacian (`Laplacian CV_64F` → `meanStdDev` → std²)

---

## 4. Auto-capture loop (ไม่มีปุ่มสแกน)

```ts
const POLL_MS = 100           // ถี่พอแยก "มือลอยช้า" ออกจาก "สั่น"
const TRACK_WINDOW = 10       // ดูย้อน 10 รอบ = 1 วิ
const TRACK_NEED = 5          // ต้องเห็นบัตร "ที่เดิม" ≥ 5 รอบในหน้าต่าง
const TRACK_SPAN = 9          // และรอบแรกที่เห็นที่เดิมต้องย้อนไป ≥ 9 รอบ (~0.8 วิ) — บัตรที่เลื่อนช้า ๆ ไม่ผ่าน
const TRACK_IOU = 0.85        // "ที่เดิม" = IoU ของ bounding box แนวแกน ≥ 0.85 เทียบกับ quad ล่าสุด
const GLARE_MAX = 0.06
const RETRY_GAP_MS = 1500     // อ่านไม่สำเร็จ → เว้นก่อนลองใหม่
const BURST_COUNT = 3, BURST_GAP_MS = 120   // ทั้งชุด ~0.25 วิ ก่อนผู้ใช้ทันเอาบัตรออก
const BLUR_RATIO = 0.7        // ภาพในชุดต้องคม ≥ 70% ของภาพคมสุด
```

ทุก tick:
1. `hit = detect()` → push `hit?.quad ?? null` ลง `recent[]` (เก็บ 10 ล่าสุด); ถ้า hit → `lastQuad = hit.quad`
2. `same[i] = recent[i] && IoU(recent[i], lastQuad) ≥ 0.85` → `count`, `span = len-1 - indexOf(true)`
3. `steady = span ≥ TRACK_SPAN ? count : min(count, TRACK_NEED-1)` · ต้องเห็นบัตรใน 5 รอบล่าสุดด้วย
4. แถบความคืบหน้า = `steady / TRACK_NEED`
5. ครบ + `glare < 6%` + เลย `RETRY_GAP_MS` → **แคป**: ล้าง `recent`, เก็บ `blockedFrame = sample()` แล้วเรียก `readCard()`
6. **กันอ่านซ้ำบัตรใบเดิม**: ถ้า `blockedFrame` ยังอยู่ ให้ข้ามจนกว่าภาพจะเปลี่ยน — เทียบภาพ grayscale 96×60 แบ่ง 4×4 ช่อง เอาค่าต่างเฉลี่ยของ "ช่องที่ต่างมากที่สุด" ≥ **20** (บัตรเล็กในภาพก็จับได้; ค่าเฉลี่ยทั้งภาพจะโดนพื้นหลังเจือจาง)
   - ย่อเป็น 2 ขั้น (เฟรม → 384×240 → 96×60) + `imageSmoothingQuality='high'` — ย่อ 20 เท่าครั้งเดียวเกิด aliasing ค่ากระโดดตลอด

"อยู่กับที่" ≠ "นิ่งสนิท": มือสั่นนิดหน่อยผ่าน (แคปชุดแล้วเลือกภาพคม) แต่บัตรที่เลื่อน/ยกเข้า-ออกไม่ผ่าน

### 4.1 แคปชุด + ดัดบัตร (`captureBurst`)
1. **เก็บเฟรมก่อน** (drawImage เต็มความละเอียดลง canvas) ทั้ง 3 ภาพ แล้วค่อยแปลง JPEG ทีหลัง (แปลงช้า)
2. แต่ละภาพ: หาบัตรใหม่บนภาพนั้น (ย่อ 640) — ไม่เจอ → ใช้ quad ล่าสุดจาก `detect()` ถ้าไม่เกิน **800 ms**
3. scale quad กลับเป็นพิกัดเต็ม → **ขยาย 8% จากจุดกลาง** (กันตัดขอบตัวหนังสือ) → `getPerspectiveTransform` + `warpPerspective(INTER_LINEAR, BORDER_REPLICATE)` เป็นกว้าง **1400 px** สูงตามสัดส่วนจริงของ quad (บัตร 1.59 / passport 1.42 — ไม่บีบ)
4. JPEG quality 0.92 · ภาพที่ไม่เห็นบัตรเลย → **ไม่ส่ง OCR** (outcome `skip` ลองใหม่ได้ทันที)

### 4.2 `readCard()` — ยืนยันผลจากหลายภาพ
```
shots = burst.filter(card).sort(by sharpness desc)
usable = shots.filter(s => s.sharpness >= shots[0].sharpness * 0.7)
แสดง snapshot ภาพแรก + "แคปภาพแล้ว เอาบัตรออกได้เลย · กำลังอ่านบัตร…"
ตั้ง timer 4 วิ → "ระบบอ่านช้ากว่าปกติ กรุณารอสักครู่"

for s in usable (ทีละภาพ):
  r = OCR(s)
  if r.rejected → แจ้ง "<ใบขับขี่>ใช้ไม่ได้ — กรุณาใช้บัตรประชาชน Passport หรือบัตรต่างด้าว"; หยุด
  if r.card_no:
     seen[r.card_no]++
     if r.card_no_sure || seen[r.card_no] >= 2 → ใช้ผลนี้; break
     continue                         // เลขไม่มั่นใจ → ต้องอ่านได้เลขเดียวกันอีกภาพ
  if !r.card_like → break             // ไม่ใช่บัตรเลย ไม่ต้องลองภาพอื่น (ประหยัดโควต้า)

ไม่ได้เลข:
  cardLike         → "อ่านเลขบัตรไม่ชัด — ถือบัตรให้นิ่ง ไม่ให้แสงสะท้อนหรือนิ้วบังเลขบัตร"
  ข้อความ ≥ 15 ตัว → "ภาพนี้ไม่ใช่บัตร — หันด้านที่มีรูปถ่ายเข้ากล้อง"
  น้อยกว่า          → "อ่านตัวหนังสือบนบัตรไม่ได้ — หันด้านหน้าบัตรเข้ากล้อง"

ได้เลข → อ่านภาพที่เหลือพร้อมกัน (Promise.all) → โหวตชื่อจากทุกภาพที่ได้เลขเดียวกัน
```
**โหวตชื่อ** (OCR อ่าน ต↔ด พลาดบางภาพ): ใช้เฉพาะผลที่จำนวนคำ = มากสุด (ภาพเบลออ่านคำหาย) แล้วเลือกคำที่ซ้ำมากสุด **ทีละตำแหน่ง**; เสมอ = ภาพแรก

รายละเอียด UX อื่น:
- ข้อความเหตุผลค้างอย่างน้อย **2.5 วิ** ให้อ่านทัน · แช่ snapshot อย่างน้อย **0.7 วิ** (OCR เร็วเกินจนผู้ใช้ไม่เห็น)
- error ข้อความ "รอสักครู่" (429) / "เชื่อมต่อระบบไม่ได้" → แสดงตรง ๆ, อื่น ๆ → "ระบบอ่านบัตรขัดข้อง — แจ้งเจ้าหน้าที่"
- โหมด debug `?debug=1`: แสดงวิธีที่เจอ/สัดส่วน/% กว้าง/glare + ปุ่มบันทึกเฟรมดิบ (ไว้เก็บภาพจากกล้องจริงมาจูน)
- ไม่มีปุ่มสแกน — วางบัตรแล้วแคปเอง · ใช้ตัวหนังสือใหญ่ถ้าผู้ใช้ทั่วไปใช้เอง

### 4.3 State machine
```
idle ──(เห็นบัตรนิ่ง+ไม่ glare)──► checking ──(มีภาพบัตร, ส่ง OCR)──► reading ──ok──► ส่งผลให้แอป ──► idle
  ▲  ◄──glare──► glare                │ skip (ไม่มีภาพบัตร) ─► idle          │ fail
  └───────────── notice ◄──────────────────────────────────────────────────┘   (ค้าง ≥2.5s, หายเมื่อบัตรออกจากภาพ)
```

---

## 5. OCR service (Python / FastAPI)

### 5.1 Engine
- **Typhoon OCR** (SCB10X, VLM อ่านไทย+อังกฤษดีมาก) ผ่าน **OpenAI-compatible API**
  - Cloud: `https://api.opentyphoon.ai/v1` + `TYPHOON_API_KEY` (ฟรี: 2 req/วิ, 20 req/นาที)
  - Self-host (GPU): vLLM `--model typhoon-ai/typhoon-ocr1.5-2b --served-model-name typhoon-ocr --max-model-len 49152` → `TYPHOON_BASE_URL=http://<host>:8000/v1`
- requirements: `fastapi`, `uvicorn[standard]`, `python-multipart`, `typhoon-ocr==0.4.1` (+ apt `poppler-utils` — แพ็กเกจเรียกตอนเช็คชนิดไฟล์)
- เปลี่ยน engine ได้ (Gemini/Claude/GPT vision, PaddleOCR ฯลฯ) ตราบใดที่คืน **รายการบรรทัดข้อความ** — parser ไม่ผูกกับ engine
- Tesseract เคยใช้ก่อนหน้า — อ่านไทยแย่กว่ามาก (ำ → ํ+า, เว้นวรรคกลางคำ, < ใน MRZ เป็น K/L) parser ยังมี normalize รองรับ

### 5.2 Endpoint
```
POST /read-card   multipart: file=<jpg>, card_type=AUTO|THAI_ID|PASSPORT|ALIEN
→ 200 {
  "card_type": "THAI_ID" | "PASSPORT" | "ALIEN",
  "card_no": "1234567890123",
  "card_no_sure": true,          // false = ฝั่งหน้าเว็บต้องอ่านได้เลขเดียวกันจากอีกภาพ
  "full_name": "นาย สมชาย ใจดี",
  "full_name_en": "Mr. Somchai Jaidee",
  "card_like": true,             // ข้อความดูเป็นหน้าบัตร แม้หาเลขไม่เจอ
  "alien_kind": "" | "NON_THAI_ID" | "NO_STATUS_ID" | "WORK_PERMIT",
  "rejected": "" | "DRIVING_LICENCE" | "STUDENT_CARD" | "GOVERNMENT_OFFICER_CARD" | "BANK_CARD" | "SOCIAL_SECURITY_CARD",
  "other_type": "",
  "lines": ["...", "..."]        // ข้อความดิบ (ใช้นับว่ามีตัวหนังสือไหม)
}
GET /health → {"ok", "base_url", "model", "has_key"}
```

### 5.3 การเรียก Typhoon (จุดที่ต้องระวัง)
```python
messages = prepare_ocr_messages(pdf_or_image_path=tmp_jpg, task_type="v1.5", figure_language="Thai")
client = OpenAI(base_url=BASE_URL, api_key=KEY or "no-key", timeout=30, max_retries=0)
resp = client.chat.completions.create(
    model="typhoon-ocr", messages=messages,
    max_tokens=800,                           # ⚠️ ocr_document() ตั้ง 16384 — MRZ "<<<<" ทำโมเดลพิมพ์วนจนครบ = รอเป็นนาที
    stop=["<" * 45, "&lt;" * 45],             # MRZ ยาวสุด 44 ตัว เกินนั้น = วน → หยุด
    extra_body={"repetition_penalty": 1.1, "temperature": 0.1, "top_p": 0.6})
```
- **ไม่ต้องหมุนภาพอ่านซ้ำ** — VLM อ่านบัตรเอียง/กลับหัวได้เอง (ประหยัดโควต้า)
- รันใน threadpool + `BoundedSemaphore(OCR_CONCURRENCY=2)` — กันโดน 429 จาก API ฟรี; เกินรอคิว
- map error → HTTP: RateLimit → **429** "ระบบอ่านบัตรมีผู้ใช้เยอะ" · Timeout → 504 · APIStatus → 502 · ต่อไม่ได้/ไม่มี key → 503
- `OCR_DEBUG=1` print ผลลง log — **มีข้อมูลบนบัตร ห้ามเปิดบน production**; ไม่เก็บภาพลงดิสก์ (tempfile ลบทันที)

### 5.4 ล้าง Markdown → บรรทัด
Typhoon คืน Markdown/HTML (มีตาราง, `<figure>`, `&lt;`):
1. `html.unescape` ก่อน (MRZ `P<THA` มาเป็น `P&lt;THA`)
2. ตัด `<figure>…</figure>` (คำบรรยายรูปถ่าย/ตราครุฑ)
3. `<td>/<th>` → เว้นวรรค · `<br>`, `<tr>`, `<p>`, `<div>`, `<table>` → ขึ้นบรรทัด · แท็กอื่นทิ้ง
4. ต่อบรรทัด: ตัด `#`, bullet, `**`, `|`, `` ` ``, ยุบช่องว่าง, ตัด `: -` หัวท้าย, ทิ้งบรรทัดที่เป็น `---` ล้วน

---

## 6. Parser — แยกประเภท / เลข / ชื่อ จากบรรทัดข้อความ

กฎที่ parser ต้องมี (ทุกข้อมาจากผล OCR จริงที่เคยพลาด) — แนะนำเขียน unit test จากผล OCR จริงคู่กันไป

### 6.1 ลำดับใน `parse_card(card_type, lines)`
1. **บัตรที่ไม่รับ** เช็คก่อนเสมอ (regex ทั้งแบบมีและไม่มีช่องว่าง):
   - `DRIVING_LICENCE`: `ใบอนุญาตขับ|ขับรถ|ขับขี่|รถยนต์|driving licence|licence no` — ⚠️ ใบขับขี่มีเลขประชาชน 13 หลัก checksum ถูก ถ้าไม่ดักจะถูกนับเป็นบัตรประชาชน · ⚠️ ห้ามจับ "ใบอนุญาต**ทำงาน**" (บัตรต่างด้าว)
   - `STUDENT_CARD`, `GOVERNMENT_OFFICER_CARD`, `BANK_CARD` (`visa|mastercard|debit|credit|ธนาคาร|valid thru`), `SOCIAL_SECURITY_CARD`
2. `AUTO` → `detect_type(lines)` แล้ว parse ตามประเภทนั้น
3. ถ้าได้ทั้งชื่อไทย+อังกฤษ → `fix_thai_by_english` (6.5)

### 6.2 `detect_type` (ลำดับสำคัญ)
1. คำว่า passport/หนังสือเดินทาง (รวมสะกดเพี้ยน Levenshtein ≤ 2 เช่น `PASSP0RT`) / `P<XXX` / **ช่วงวันที่ MRZ บรรทัด 2 ผ่าน check digit 2 ตัว** / MRZ เลขผ่าน → `PASSPORT`
2. คำบัตรต่างด้าว (`ไม่มีสัญชาติ|non-thai|ไม่มีสถานะทางทะเบียน|ใบอนุญาตทำงาน|work permit`) → `ALIEN`
3. เลข 13 หลัก "ไม่มั่นใจ" + มีบรรทัดเลข passport (`AA 1234567`) → `PASSPORT` (passport ไทยพิมพ์เลขประชาชนติดวันเกิด)
4. เลข 13 หลัก: ขึ้นต้น `0` → `ALIEN`, `1–8` → `THAI_ID`
5. หัวบัตรประชาชน → `THAI_ID` · เลข passport → `PASSPORT` · บอกไม่ได้ → `THAI_ID` (ผู้ใช้ส่วนใหญ่)

### 6.3 เลขบัตรประชาชน 13 หลัก
```python
def thai_id_valid(d):   # checksum
    s = sum(int(d[i]) * (13 - i) for i in range(12))
    return (11 - s % 11) % 10 == int(d[12])
```
- แก้ตัวที่ OCR สลับกับเลข **เฉพาะ token ที่เป็นตัวเลข ≥ ครึ่ง**: `O o D→0, I l |→1, S s→5, B→8, Z z→2, G→6` · เลขไทย `๐–๙` → อารบิก · ตัด `-` `.`
- **มั่นใจ (`sure=True`)**: ต่อ token ตัวเลขล้วนที่ติดกันในบรรทัด (บัตรพิมพ์ `1 2345 67890 12 3`) ได้ **พอดี 13 หลัก** + checksum ถูก
- **ไม่มั่นใจ**: กลุ่มยาวเกิน 13 → ช่วง 13 หลักที่ checksum ถูก; หรือดึงตัวเลขทั้งบรรทัด (เลขติดตัวอักษร `Number1528900003Nationa`) — โอกาสบังเอิญผ่าน checksum ~1/10 → หน้าเว็บต้องยืนยันจากอีกภาพ
- ⚠️ ต่อเฉพาะ token ตัวเลขล้วน — ป้ายที่อ่านเพี้ยนมักมีเลขติดท้าย (`a9Us2jnqJs291`) ถ้าต่อด้วยจะเกิน 13
- **checksum ไม่ผ่าน = ไม่รับเลย**

### 6.4 Passport (MRZ, ICAO 9303 TD3: 2 บรรทัด × 44)
```python
def mrz_check(s):   # น้ำหนัก 7,3,1 · 0-9=ค่า, A-Z=10-35, <=0
    return sum((int(c) if c.isdigit() else ord(c)-55 if 'A'<=c<='Z' else 0) * (7,3,1)[i%3]
               for i, c in enumerate(s)) % 10
```
- normalize ก่อน: ตัดช่องว่าง, `x « ๔ ๕` → `<`, upper
- บรรทัด 2: `^([A-Z0-9<]{9})(\d)([^\d]{3})` — เลข 9 ตัว + check digit (ผ่าน = `sure`) + ประเทศ (ยอมตัวเพี้ยน เช่น `TหA`)
- บรรทัด 1: `^P[A-Z<]([A-Z<]{3})([A-Z<]{2,})` = `นามสกุล<<ชื่อ<ชื่อกลาง`; รองรับ P หายถ้าบรรทัดยาว ≥30 และมี `<` ≥ 8 · บรรทัด 1 ที่มีเลข ≤ 4 ตัว → เลขนั้นคือ `<` ที่อ่านผิด · ทิ้งท่อนชื่อที่เป็น `K/L/X` ล้วน (Tesseract อ่าน `<` เป็น K/L)
- check digit ไม่ผ่าน → ยอมเฉพาะเมื่อเจอบรรทัด 1 ด้วย
- ไม่มี MRZ → เลขจากช่องบนหน้า (`[A-Z]{1,2}\d{6,8}` หรือบรรทัดสั้น `A A 7 9 0 9 7 0 0`) = **ไม่มั่นใจ**, ต้องดูเป็นหน้า passport
- ชื่ออังกฤษ: MRZ → เติมคำนำหน้าจากช่อง `Title/Name` (`MR|MRS|MISS|MS|MSTR`, OCR อ่าน `WR`/`R` = MR) → Title Case · ไม่มี MRZ → ช่อง Title/Name + Surname (บรรทัดตัวพิมพ์ใหญ่ด้านบน) · แก้ `l | 1 ! → I`, `0 → O`, `) ] → J` ในคำตัวพิมพ์ใหญ่
- ชื่อไทย (passport ไทย): ช่อง `ชื่อภาษาไทย / Name in Thai` (บรรทัดเดียวกันหรือถัดไป, หยุดถ้าเจอป้ายช่องอื่น) · ข้าม `Name in Thai` ไม่ให้เป็นชื่ออังกฤษ "In"

### 6.5 ชื่อไทย / อังกฤษ (บัตรประชาชน)
- ชื่อไทย: บรรทัดที่มีป้าย `ชื่อตัวและชื่อสกุล` → ไม่มี: บรรทัดถัดจากเลขบัตร (≤ 3 บรรทัด) → บรรทัดแรกที่มีคำนำหน้า
  - รูปแบบ = `[คำนำหน้า] ชื่อ นามสกุล` → คำนำหน้า + 2 คำถัดไป
  - normalize: `ํ+า → ำ`, ลบช่องว่างระหว่างอักษรไทย, `น ส`/`น,ส.`/`นส` → `น.ส.`, แยก `นายสมชาย` → `นาย สมชาย` (เฉพาะคำแรก + ส่วนที่เหลือขึ้นต้นคำได้ — `นางาม` ไม่แยก, นามสกุล `นายกุล` ไม่โดน)
  - ทิ้งเศษป้ายที่สระหล่น (`ชือตัวและ`), ตัวอังกฤษ/สัญลักษณ์ปน
  - คำนำหน้าอ่านเพี้ยน → จับคู่ใกล้สุด (ผิด ≤1 ตัว) · **อ่านไม่ออก = ไม่ใส่ ไม่เดา** · ไม่เดาคำนำหน้าไทยจากอังกฤษ
- ชื่ออังกฤษ: ค่าหลังป้าย `Name` + `Last name` **เท่านั้น** (ไม่เดาจากบรรทัดอื่น)
  - ป้ายเพี้ยนได้ (Levenshtein): `Nate`, `Lasl nane`, `Last narne`, `Lastname`, ติดค่า `NameMissWilasinee`
  - Typhoon รวม Name กับ Last name บรรทัดเดียว → split ที่ `last name` กลางบรรทัด
  - ค่าว่างหลังป้าย → ใช้บรรทัดถัดไป (ถ้าไม่ใช่ป้ายอีกอัน) · หยุดเมื่อเจอตัวเลข/สัญลักษณ์ · `MissX` → `Miss X` · ตัวใหญ่/เล็กล้วน → Title Case
- **`fix_thai_by_english`**: OCR อ่าน ต↔ด, บ↔ป พลาด (หยักบนหายเมื่อเบลอ) → เทียบโครงเสียงกับชื่ออังกฤษ (ต=t ด=d บ=b ป=p, ตัด h/สระ) ลองสลับเฉพาะ **พยัญชนะต้น** (ตัวสะกด ต/ด ออก t เหมือนกัน ตัดสินไม่ได้) เปลี่ยนเมื่อใกล้กว่าชัด ๆ เท่านั้น · จับคู่คำต่อคำเมื่อจำนวนคำเท่ากัน — `"ขันดี" + "Khantee" → "ขันตี"`

### 6.6 บัตรต่างด้าว (3 แบบ)
| `alien_kind` | ข้อความบนบัตร | เลข | ชื่อไทย |
|---|---|---|---|
| `WORK_PERMIT` | `ใบอนุญาตทำงาน / work permit` | หลังป้าย `Work Permit No. / ใบอนุญาตทำงานเลขที่` — 13 หลักขึ้นต้น 0 (**ไม่ใช้ checksum แบบบัตรประชาชน**) = sure | `ชื่อผู้รับอนุญาตให้ทำงาน` (ชื่ออังกฤษอยู่บรรทัดเดียวกัน) |
| `NO_STATUS_ID` (บัตรขาว) | `ไม่มีสถานะทางทะเบียน` | 13 หลัก ขึ้นต้น 0 | ป้าย `ชื่อ` + `ชื่อสกุล` แยกบรรทัด |
| `NON_THAI_ID` (บัตรชมพู) | `คนซึ่งไม่มีสัญชาติไทย / non-thai` | 13 หลัก ขึ้นต้น 0 | เหมือนบัตรขาว |
- เลขขึ้นต้น 1–8 = คนไทย → โหมดต่างด้าวไม่รับ
- checksum ไม่ผ่านแต่ขึ้นต้น 0 → ยอมแบบไม่มั่นใจ (บางชุดไม่ใช้ checksum)

### 6.7 `card_like` (ดูเป็นหน้าบัตรไหม — ใช้แยก "อ่านเลขไม่ชัด" vs "ไม่ใช่บัตร")
`บัตรประจำตัว|ประชาชน|ไม่มีสัญชาติ|identification|national id|id card|non thai|date of birth|สถานะทางทะเบียน|ใบอนุญาตทำงาน|work permit` หรือ passport hint

---

## 7. ความเป็นส่วนตัว / ความปลอดภัย
- OpenCV รันในเครื่อง — ส่งออกเฉพาะภาพตัวบัตรที่ดัดแล้ว (ไม่มีหน้าคน/พื้นหลัง) และเฉพาะเมื่อเห็นบัตรจริง
- ไม่เก็บภาพบัตรบน server (tempfile ลบทันที) · ไม่ log ข้อมูลบัตรบน production
- ถ้าใช้ cloud OCR = ข้อมูลส่วนบุคคล (PDPA) ออกนอกองค์กร → ทางเลือก self-host vLLM
- endpoint OCR ควรอยู่หลัง auth + จำกัดขนาดไฟล์ (เช่น ≤ 8 MB) + rate limit
- OCR ไม่ได้พิสูจน์ว่าบัตรแท้ — ใช้เป็นตัวช่วยกรอกข้อมูล ไม่ใช่การยืนยันตัวตน

---

## 8. Checklist สร้างในโปรเจคใหม่
- [ ] เปิดผ่าน https/localhost · getUserMedia 1920×1080 environment + continuous focus/exposure/WB
- [ ] watchdog กล้อง (ended / เฟรมค้าง 5 วิ → reconnect ทุก 3 วิ) · Wake Lock
- [ ] OpenCV.js dynamic import **ผ่านกล่อง `{cv}`** · `.delete()` ทุก Mat ใน `finally`
- [ ] detect: ย่อ 640 → blur → Canny แยก RGB → Hough → lines → parallel → contour · aspect 1.25–1.8 · area 3–90%
- [ ] วาด polygon บัตรทับวิดีโอ (`svg slice` + `video object-cover`)
- [ ] tracking 10 รอบ / ≥5 ที่เดิม (IoU ≥ 0.85) / span ≥ 9 · glare < 6% · แถบความคืบหน้า
- [ ] burst 3×120ms → warp (+8% pad) กว้าง 1400 → เรียงความคม → ทิ้ง < 70%
- [ ] กันอ่านซ้ำบัตรเดิม (frame diff 96×60, 4×4 tiles, ≥ 20) · retry gap 1.5 วิ
- [ ] แช่ snapshot + "เอาบัตรออกได้" ระหว่างอ่าน · "ระบบอ่านช้า" หลัง 4 วิ
- [ ] ยืนยันเลข: `sure` หรือเลขเดียวกัน ≥ 2 ภาพ · โหวตชื่อ
- [ ] ข้อความเหตุผล 4 แบบ (บัตรที่ไม่รับ / อ่านเลขไม่ชัด / ไม่ใช่บัตร / ไม่เห็นตัวหนังสือ) ค้าง ≥ 2.5 วิ
- [ ] OCR service: max_tokens 800 + stop `<`×45 · concurrency 2 · map 429/502/503/504
- [ ] Markdown → lines (unescape ก่อน, ตัด figure)
- [ ] parser: rejected ก่อน → detect_type → checksum 13 หลัก / MRZ 7-3-1 → ชื่อ → fix ต↔ด จากอังกฤษ
- [ ] unit test parser ด้วยผล OCR จริง (เก็บ `lines` จาก `?debug=1` / `OCR_DEBUG=1` บนเครื่อง dev)

## 9. ข้อจำกัดที่รู้แล้ว
- หาขอบบัตรได้ ~45% ต่อเฟรม — แย่สุดเมื่อ **ถือสองมือบังมุม + เอียง** และ **บัตรบนเสื้อสีเข้ม** (tracking แบบ 5-ใน-10 ช่วยได้ แต่ถ้าแทบไม่เจอเลยก็ไม่แคป) → ทางแก้ที่ยังไม่ได้ทำ: แท่นวางบัตร / พื้นหลังสีตัดกัน / โมเดล detection (YOLO/MediaPipe) แทน Hough
- API ฟรีของ Typhoon จำกัด 20 req/นาที — จุดสแกนหลายจุดพร้อมกันควร self-host
- อ่านเฉพาะ **ด้านหน้า** บัตร · passport ต้องเป็นหน้าข้อมูล (มี MRZ)
