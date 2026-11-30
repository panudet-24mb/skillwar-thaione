⚠️ DEGRADED: single-context (ทำตาม brief ของ agent หลักแบบอ่านอย่างเดียวในบริบทเดียว ไม่ได้แยก Assessment A/B เป็น sub-agent สองตัว ทำ A (ดูด้วยตา) ก่อน แล้วจึงอ่านผล detector)

# OneGov v3: รีวิวรวม impeccable (critique) + design-taste-frontend + ui-ux-pro-max

- เป้าหมาย: `mockup/index.html` (663 บรรทัด) + `mockup/tokens.css` (68 บรรทัด)
- ภาพที่ใช้ตรวจ: เดสก์ท็อป 1440 (`/tmp/a2.png`, `/tmp/a3.png` สูง 7600 เพื่อดู footer), มือถือ 390 (`/tmp/m390.png`), 320 (`/tmp/m320.png`)
- เครื่องมือที่รัน: `impeccable context`, `impeccable detect --json`, `ui-ux-pro-max/scripts/search.py` (`--design-system`, `--domain style`, `--domain ux`, `--domain typography`)
- กรอบการตัดสิน: ผู้ใช้ **ล็อกทิศทาง woowey.ai** ไว้แล้ว (สว่าง พาสเทล เป็นมิตร กล่องแชทมีขอบรุ้งเรือง การ์ดพาสเทล ไทล์บริการมีเลข แท็บเดโมผู้ช่วย) ตามกฎ impeccable "The brief wins" รีวิวนี้จึงไม่เสนอให้เปลี่ยนเป็นสไตล์ราชการเรียบ ๆ แต่ตัดสินว่าทำทิศทางนี้ได้ประณีตแค่ไหน
- Design Read (taste §0.B): *หน้า landing ของบริการรัฐสำหรับประชาชนทั่วไปรวมผู้สูงอายุ ภาษาภาพสดใส พาสเทล เป็นมิตร เอนไปทาง woowey: แชทเป็นพระเอก + การ์ดพาสเทล + ไทล์มีเลข*
- Dials ที่ใช้ตัดสิน: `DESIGN_VARIANCE 5 / MOTION_INTENSITY 3 / VISUAL_DENSITY 4` (preset public-sector คือ 3/2/5 แต่ brief สายสนุกดึง variance ขึ้นได้ ส่วน motion ต้องต่ำเพราะมีผู้สูงอายุ)

---

## 1. สรุปเร็ว

ทิศทางมาถูกแล้ว และหน้าดูสะอาดกว่า v1/v2 ชัดเจน กล่องแชทขอบรุ้ง ชิปตัวอย่างที่มีจุดสีพาสเทล การ์ดสีดำ "กับ OneGov" และป้ายสถานะ 3 ระดับ ล้วนทำงานได้ดี จุดที่ยังทำให้หน้าดู "ทำจากเทมเพลต" มีสามเรื่อง

1. **จังหวะหน้าซ้ำกัน**: หัวข้อ h2 จัดกลาง 2 บรรทัด ขึ้นบรรทัดใหม่ด้วย `<br>` เหมือนกัน 4 จาก 5 section ทำให้ทุก section ดูเป็นแม่พิมพ์เดียวกัน
2. **สีพาสเทลไม่มีความหมาย**: ไทล์ 23 ใบหมุนสีตามลำดับ `i % 6` (บรรทัด 513) สีจึงไม่ได้บอกอะไรเลย และสีโทน (ม่วง/ส้ม) ไปโผล่เป็นสีตัวหนังสือหัวข้อในการ์ดเรื่องราว
3. **รายละเอียดฝีมือที่ยังหลุด**: ขอบแข็งของพื้นหลังไล่สีใน hero, highlight "บอกเรา" ทำให้เกิดช่องว่างกลางคำ, ภาษาไทยตัดบรรทัดกลางคำ (ผู้|ช่วย, เป๋า|ตัง, รู้ที|หลัง), nav ล้นจอที่ 320px และหน้าจบด้วยแผ่นสีกรมท่าทึบที่ขัดกับคำว่า "สว่าง"

---

## 2. Design Health Score (Nielsen)

| # | Heuristic | คะแนน | ประเด็นหลัก |
|---|---|---|---|
| 1 | Visibility of System Status | 3 | hint ใต้กล่องแชทเป็น aria-live, ตัวกรองบอกจำนวน, ผู้ช่วยค่อย ๆ แสดงข้อความ ยังไม่มีสถานะ "กำลังคิด" |
| 2 | Match System / Real World | 3 | ภาษาพูดดีมาก แต่เลข `01 / 03` และเลขไทล์ 01–23 ไม่มีความหมายในโลกจริง |
| 3 | User Control and Freedom | 3 | การ์ดยืนยันก่อนส่งดีมาก ยังไม่มีปุ่มล้างคำตอบ/ถามใหม่ |
| 4 | Consistency and Standards | 2 | ระบบตัวเลข 3 ชุด (`01 / 03`, แท็บ `01`, ไทล์ `01`), สีโทนถูกใช้ทั้งเป็นพื้นการ์ดและสีหัวข้อ |
| 5 | Error Prevention | 3 | ป้ายสถานะบอกล่วงหน้าว่าต้องไปสำนักงานไหม ช่วยไม่ให้เสียเที่ยว |
| 6 | Recognition Rather Than Recall | 3 | ชิปตัวอย่างช่วยมาก แต่แค็ตตาล็อก 24 ใบเปิดพร้อมกันหมด |
| 7 | Flexibility and Efficiency | n/a | หน้า Persuade |
| 8 | Aesthetic and Minimalist Design | 2 | fan ใต้ hero ซ้ำกับแค็ตตาล็อก, หัวข้อเหมือนกันทุก section, footer มืดและเลอะ |
| 9 | Error Recovery | 3 | ข้อความว่างเปล่าชัด, "แจ้งว่าคำตอบไม่ถูกต้อง" ดี |
| 10 | Help and Documentation | n/a | หน้า Persuade (มี FAQ แต่ไม่นับคะแนน) |
| **รวม** | | **22/32** | ดี ยังต้องเกลาให้ประณีต |

---

## 3. Design Specificity Verdict

**ความเห็นจากการดูด้วยตา:** hero กล่องแชท + ชิป + ป้ายสถานะ "ออนไลน์ได้ครบ / บางขั้น / ต้องไปสำนักงาน" เป็นของ OneGov จริง เอาไปใช้กับสินค้าอื่นไม่ได้ ส่วนที่ "ใครก็ใช้ได้" คือ (ก) การ์ดเรื่องราว 3 ใบเท่ากันพร้อมเลข `01 / 03` (ข) หัวข้อ section จัดกลางเหมือนกันทุกที่ (ค) footer มืดพร้อมหยดไล่สีและ wordmark ตัวใหญ่จาง ๆ ซึ่งเป็นท่ามาตรฐานของเว็บ AI

**ผลจาก detector** (`impeccable detect`, 8 รายการ):
- `ai-color-palette`: ตัวหนังสือสีม่วง `#6741b1` บนหัวข้อ เป็น `.beat.t-lilac h3` ที่ได้สีจาก `.t-lilac{color:var(--tone-lilac)}` (บรรทัด 121) **เจอจริง** แก้ในข้อ P2-1
- `low-contrast 1.2:1`: `.wordmark` (บรรทัด 266) เป็นของตกแต่ง `aria-hidden` เข้าข่าย false positive แต่ยืนยันว่า wordmark แทบมองไม่เห็นและทำให้ footer ดูขุ่น
- `dark-glow`: เงาสีน้ำเงินของ `.btn` บนพื้น `.final` (บรรทัด 46 + 252) **เจอจริง** หายไปเองถ้าทำตาม P1-4
- `cramped-padding` ×5 บน `<details>`: false positive เพราะ `summary` มี `min-height:3.4rem` และจัดกลางแนวตั้งอยู่แล้ว

---

## 4. สิ่งที่ควรเก็บไว้ (อย่าแตะ)

1. **กล่องแชทขอบรุ้ง** (บรรทัด 53–59, 104–108): ขอบรุ้งเรืองจาง ๆ ตลอด และหมุนเฉพาะตอน focus ถือว่าคุมดีมาก ตรงกับ woowey และไม่ทำให้ผู้สูงอายุวอกแวก
2. **ชิปตัวอย่างที่มีจุดไอคอนพาสเทล** (116–123): ทำให้หน้าสว่างโดยไม่ต้องใช้พาสเทลเป็นพื้นใหญ่ ใช้เป็นต้นแบบให้ส่วนอื่นได้
3. **ป้ายสถานะ 3 ระดับ + ไอคอน** (62–65): สีไม่ใช่ตัวบอกความหมายอย่างเดียว มีไอคอนและคำกำกับด้วย ผ่าน `color-not-only`
4. **การ์ดสีดำ "กับ OneGov" + เส้นรุ้ง** (165–167): เป็นจุดตัดกันที่ดีที่สุดของหน้า
5. **ปุ่มขนาดตัวอักษร ก ก ก** (82–84, 316–320) และ `--fs-root:18px`: เหมาะกับผู้สูงอายุ ต้องเก็บไว้แน่นอน (แต่ดู P0-1 เรื่องล้นจอ)
6. **การ์ดยืนยันก่อนส่ง / "ผู้ช่วยไม่ขอรหัสผ่าน"** ในแท็บผู้ช่วย: ทำให้หน้าน่าไว้ใจ
7. Token: radius 10/18/28/pill ใช้สม่ำเสมอ (taste Shape Lock ผ่าน), เงาย้อมสีน้ำเงิน ไม่ใช่สีดำ, ไม่มี em-dash ในข้อความที่มองเห็น, เคารพ reduced-motion

---

## 5. ปัญหาเรียงตามความสำคัญ (พร้อมบรรทัดและโค้ดที่ต้องเปลี่ยน)

### P0-1 · Nav ล้นจอที่ 320px ปุ่มขนาดตัวอักษรถูกตัดหาย
ที่ 320px ปุ่ม "ก" ตัวที่ 2–3 ตกขอบขวา (เห็นใน `/tmp/m320.png`) ปุ่ม "ตัวใหญ่" ซึ่งผู้สูงอายุต้องใช้มากที่สุดหายไปเลย คำนวณคร่าว ๆ: padding 16 + pill ~210 + gap 12 + กลุ่ม fs 124 + 16 = ~378px > 320
**แก้** (ต่อจากบรรทัด 91):
```css
@media (max-width:24rem){
  .nav{padding:0 var(--space-2xs);gap:var(--space-3xs)}
  .fs button[data-fs="16"]{display:none} /* ที่จอเล็กเก็บไว้แค่ ปกติ/ใหญ่ ผู้ใช้กลุ่มนี้ไม่ต้องการตัวเล็กลง */
}
```

### P1-1 · พื้นหลังไล่สีของ hero มีขอบแข็ง (ใต้ nav และฝั่งซ้ายกลาง hero)
`.hero::before` (บรรทัด 95–96) สูง 620px และ `.hero{overflow:hidden}` (94) ตัดหยดสีม่วง/เหลืองเป็นเส้นตรง เห็นเป็นเส้นนอนที่ y≈118 (ใต้ nav) และ y≈630 ฝั่งซ้าย เป็นอาการ "ทำไม่เสร็จ" ที่ชัดที่สุดบนจอแรก
**แก้** บรรทัด 95:
```css
.hero::before{content:"";position:absolute;inset:-6% -10% auto;height:860px;z-index:-1;pointer-events:none;
  -webkit-mask-image:linear-gradient(to bottom,transparent 0,#000 14%,#000 62%,transparent 100%);
          mask-image:linear-gradient(to bottom,transparent 0,#000 14%,#000 62%,transparent 100%);
```
(radial-gradient 4 ชั้นเดิมคงไว้)

### P1-2 · Highlight "บอกเรา" ทำให้เกิดช่องว่างกลางวลี และแถบอยู่ต่ำเกินไป
`.mark` (บรรทัด 98) มี `padding:0 0.08em` คนอ่านไทยจะเห็นเป็น "บอกเรา ␣ที่เดียว" (ภาษาไทยไม่เว้นวรรคระหว่างคำ ช่องว่างจึงอ่านเป็นการแบ่งวลี) และแถบ 58–92% อยู่ต่ำกว่าตัวอักษรไทย ซึ่งส่วนใหญ่ไม่มีหางลง ดูเหมือนพิมพ์เหลื่อม
**แก้** บรรทัด 98:
```css
.mark{background:linear-gradient(transparent 52%,var(--color-highlight) 52%,var(--color-highlight) 88%,transparent 88%);padding:0;margin-inline:-0.04em;-webkit-box-decoration-break:clone;box-decoration-break:clone}
```

### P1-3 · ไทล์พาสเทลหมุนสีตามลำดับ สีจึงไม่มีความหมาย (24 ใบเป็นสายรุ้งไร้ระเบียบ)
บรรทัด 513 `const tones=[…]` + 540 `tones[i % 6]` ทำให้สีกับสถานะชนกัน (เช่น ไทล์เหลืองแต่ป้าย "ต้องไปสำนักงาน") สายตาต้องแปลสีสองระบบพร้อมกัน ผิดกฎ taste "Color Consistency Lock" และ ui-ux `color-semantic`
**แก้**: ให้สีพื้นตามหมวดสถานะ legend กับตัวกรองจะใช้สีชุดเดียวกัน
```js
// บรรทัด 513 แทนที่
const toneBy = { ok: 't-mint', part: 't-lemon', visit: 't-peach' };
// บรรทัด 540: `class="tile ${tones[i % 6]}"` → `class="tile ${toneBy[s]}"`
```
และให้เลขไทล์ (ที่ brief ขอ) เป็นองค์ประกอบภาพจริง แทน mono ตัวจิ๋ว (บรรทัด 224):
```css
.t-lilac{--tone:var(--tone-lilac)}.t-pink{--tone:var(--tone-pink)}.t-mint{--tone:var(--tone-mint)}
.t-lemon{--tone:var(--tone-lemon)}.t-sky{--tone:var(--tone-sky)}.t-peach{--tone:var(--tone-peach)}
.tile .top{display:flex;justify-content:space-between;align-items:center;color:var(--color-ink-2)}
.tile .top>span:first-child{font-family:var(--font-display);font-weight:700;font-size:var(--text-xl);line-height:1;color:var(--tone)}
```
ถ้าอยากให้หน้ายังหลากสีแบบ woowey ให้เก็บการหมุน 6 สีไว้ที่ fan และชิปเท่านั้น

### P1-4 · ตอนจบหน้าเป็นแผ่นกรมท่าทึบ ขัดกับ brief "สว่าง" และสีหยดดูขุ่น
`.final` (252–266) เปลี่ยนธีมกลางหน้าเป็นมืด (taste §4.11 Page Theme Lock) หยดสีเขียว `oklch(86% .17 120 / .3)` ซ้อนบนกรมท่าจนกลายเป็นสีเขียวขี้ม้า (ดู `/tmp/q_foot.png`) และ wordmark 8% แทบมองไม่เห็น woowey เองจบด้วยริบบิ้นสว่าง (DESIGN.md B19)
**แก้** บรรทัด 252–256, 261–262, 266:
```css
.final{position:relative;overflow:hidden;padding:var(--space-2xl) 0 var(--space-lg);background:var(--color-paper);color:var(--color-ink)}
.final::before{content:"";position:absolute;inset:auto -10% -30% -10%;height:80%;pointer-events:none;background:radial-gradient(30% 60% at 20% 50%,var(--pastel-lilac),transparent 70%),radial-gradient(30% 60% at 50% 60%,var(--pastel-pink),transparent 70%),radial-gradient(30% 60% at 80% 50%,var(--pastel-lemon),transparent 70%)}
.final h2{font-size:var(--text-display);text-align:center;color:var(--color-ink)}
.final p.lead{text-align:center;color:var(--color-ink-2);margin:var(--space-sm) auto 0;max-width:34rem;font-size:var(--text-lg)}
.final :focus-visible{outline-color:var(--color-focus)}
.hot a{display:block;border-radius:var(--radius-md);background:var(--color-surface);box-shadow:var(--shadow-card),inset 0 0 0 1px var(--color-rule);padding:var(--space-sm);color:var(--color-ink);text-decoration:none;min-height:var(--tap)}
.hot small{display:block;color:var(--color-ink-2);font-size:var(--text-sm)}
.foot{border-top:1px solid var(--color-rule);color:var(--color-ink-2)}
.foot a{color:var(--color-blue)}
.wordmark{…;color:transparent;background:conic-gradient(from 200deg,var(--glow-stops));-webkit-background-clip:text;background-clip:text;opacity:.22}
```
และครอบ CTA หลักใน footer ด้วยวงแหวนรุ้งเดียวกับกล่องแชท (บรรทัด 475): `<a class="btn ring" href="#ask" style="border-radius:var(--radius-pill)">ถาม OneGov</a>`

### P1-5 · เบอร์สายด่วนกดโทรไม่ได้
บรรทัด 477–481 เป็น `<div>` ธรรมดา สำหรับผู้สูงอายุและคนที่จะร้องเรียน การ "กดแล้วโทรได้เลย" คือการกระทำที่มีค่าที่สุดของส่วนนี้ (ui-ux `touch-target-size`, `primary-action`)
**แก้** ทุกแถว เช่น:
```html
<a href="tel:1111"><small>ร้องเรียน / ไม่แน่ใจว่าติดต่อใคร</small><b>1111</b></a>
…
<a href="tel:191" class="sos"><small>เหตุด่วนเหตุร้าย</small><b>191</b></a>
```
```css
.hot .sos{background:oklch(95% 0.04 28);box-shadow:inset 0 0 0 1.5px var(--color-danger)}
.hot .sos b{color:var(--color-danger)}
```

### P2-1 · หัวข้อการ์ดเรื่องราวเป็นสีม่วง/ส้ม และใช้เลข `01 / 03`
- `.beat h3` สืบทอดสีจาก `.t-lilac` / `.t-peach` (บรรทัด 121–123) ทำให้ detector จับว่าเป็นม่วงแบบ AI และทำให้หัวข้อมีสามสีในแถวเดียว
- `01 / 03` (375, 380, 385) เป็น pagination ที่ taste §9.F ห้ามตรง ๆ ("NO `01 / 4`-style pagination")
- การ์ด 3 ใบกว้างเท่ากัน (taste §9.C "NO 3-column equal feature cards")
**แก้**:
```css
/* บรรทัด 159 */ .story-grid{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr) minmax(0,1.35fr);gap:var(--space-md);margin-top:var(--space-xl);align-items:stretch}
/* บรรทัด 163 */ .beat h3{font-size:var(--text-xl);margin:var(--space-xs) 0;color:var(--color-ink)}
.beat.us h3{color:var(--color-on-dark)}
.beat .num{display:inline-grid;place-items:center;width:40px;height:40px;border-radius:var(--radius-pill);background:var(--color-surface);color:var(--tone)}
```
HTML: เปลี่ยน `<span class="num">01 / 03</span>` เป็นไอคอน เช่น `<span class="num" aria-hidden="true"><svg class="i"><use href="#i-globe"/></svg></span>` (การ์ด 2 ใช้ `#i-receipt`, การ์ด 3 ใช้ `.av` รุ้ง) และใส่ class `strike` ที่มีอยู่แล้ว (บรรทัด 168) ให้วลี "เปิดเว็บกรม เว็บอบรม แอปจองคิว" ในการ์ด 1

### P2-2 · หัวข้อ section ทุกอันเป็นแม่พิมพ์เดียวกัน
บรรทัด 371, 397, 421, 445 ใช้ "บรรทัดแรก `<br>` บรรทัดที่สองครอบ `.nw`" จัดกลางเหมือนกันหมด (taste "Section-Layout-Repetition Ban") ข้อเสนอให้เปลี่ยน 2 ที่ ส่วนที่เหลือคงไว้:
- **ผู้ช่วย** (396–399): ชิดซ้ายให้ตรงกับคอลัมน์แท็บ
  ```html
  <div class="as-head"> <h2 …>…</h2><p class="sub">…</p></div>
  ```
  ```css
  .as-head{max-width:40rem} .as-head .sub{margin-inline:0}
  ```
  (ลบ class `center` ที่บรรทัด 396)
- **บริการ** (420–431): หัวข้อชิดซ้าย ตัวกรองอยู่ขวา ใช้ได้เพราะฝั่งขวาเป็นตัวควบคุมจริง ไม่ใช่ย่อหน้าลอย ๆ
  ```css
  .cat-head{display:flex;flex-wrap:wrap;justify-content:space-between;align-items:end;gap:var(--space-md)}
  .cat-head .filter{margin:0;justify-content:flex-end}
  .filter legend{text-align:right}
  ```

### P2-3 · คอลัมน์แท็บผู้ช่วยครึ่งล่างว่าง กล่องแชทมีที่ว่างก้นการ์ด
แท็บที่ไม่ได้เลือกซ่อนคำอธิบาย (บรรทัด 181) เหลือแค่ 4 บรรทัดสั้น ๆ ข้างกล่องแชทสูง 26rem (183) ที่ 1440 ฝั่งซ้ายว่างประมาณ 150px และกล่องแชทมีที่ว่างก้นประมาณ 60px
**แก้**:
```css
/* ลบบรรทัด 181 แล้วใส่ */
.tab[aria-selected=false] span span{color:var(--color-ink-2);opacity:.8}
/* บรรทัด 183 */ .chat{…;min-height:22rem}
/* บรรทัด 178: เลข mono → จุดไอคอนพาสเทลแบบเดียวกับชิป */
.tab .n{display:inline-grid;place-items:center;width:36px;height:36px;border-radius:var(--radius-pill);background:var(--pastel-sky);color:var(--color-blue);font-family:var(--font-display);font-weight:700}
.tab[aria-selected=true] .n{background:conic-gradient(from 200deg,var(--glow-stops));color:var(--color-on-dark)}
```

### P2-4 · ภาษาไทยตัดบรรทัดกลางคำ
เห็นในภาพจริง: "ผู้|ช่วยแสดงสรุป" (promise บรรทัด 451), "ผ่านแอปเป๋า|ตัง" (ไทล์ 08 บรรทัด 522), "รู้ที|หลัง" (382), "ประกัน|สังคม" (ไทล์ 10), "แห่ง|รัฐ" (ไทล์ 14 เหลือคำเดียวโดด)
**แก้**:
```css
.tile b,.tile small,.beat p,.promise li span,.sub{text-wrap:pretty}
```
และครอบคำประสมด้วย `.nw` ที่มีอยู่แล้ว: `<span class="nw">ผู้ช่วย</span>`, `'กรมการขนส่งทางบก · ผ่านแอป<span class=nw>เป๋าตัง</span>'` (ข้อมูลใน `S` ใส่ HTML ได้เพราะ `n`/`a` ไม่ผ่าน `esc`), `<span class="nw">รู้ทีหลัง</span>`, `'เปลี่ยนโรงพยาบาล<span class=nw>ประกันสังคม</span>'`

### P2-5 · ชิป 6 อัน: เดสก์ท็อปล้นเหลืออันเดียวในแถวสอง มือถือเรียงคอลัมน์เดียวไม่ตรงกัน
ที่ 1440 "ทำพาสปอร์ต" ตกลงไปอยู่แถวสองคนเดียว ที่ 320 ชิปเรียงกลางทีละอันความกว้างไม่เท่ากัน ดูขาด ๆ
**แก้** บรรทัด 116 และเพิ่ม media:
```css
.chips{…;max-width:64rem}
@media (max-width:30rem){
  .chips{display:grid;grid-template-columns:repeat(2,minmax(0,1fr))}
  .chip{white-space:normal;text-align:left;min-height:52px;line-height:1.3}
}
```

### P2-6 · fan ใต้ hero ซ้ำกับแค็ตตาล็อก ตัวหนังสือเล็ก และตกขอบจอแรก
`.fan` (149–155, 358–364) แสดง 5 บริการเดียวกับไทล์ 01–05 ตัวหนังสือหน่วยงานใช้ `--text-xs` (~14.8px) ผู้สูงอายุอ่านยาก และอยู่ที่ y≈935 ซึ่งตกขอบจอ 1440×900 ถ้าจะเก็บไว้เป็นลายเซ็น woowey (กำแพงการ์ดโค้ง 3D) ให้ทำเป็นภาพตกแต่งล้วน:
```css
.fan{…;margin-top:var(--space-lg)}
.fan small{display:none}
.fan li{flex-basis:10rem;min-height:7rem}
.fan b{font-size:var(--text-lg)}
.hero{padding:var(--space-xl) 0 var(--space-xl)}   /* บรรทัด 94: ดึงทั้งก้อนขึ้นให้ fan โผล่ในจอแรก */
```

### P3 (เล็ก)
- **lead ของ hero ยาว 31 คำ** (บรรทัด 329) เกินเพดาน 20 คำของ taste และยาว 5 บรรทัดที่ 320 ตัวอย่างซ้ำกับชิปอยู่แล้ว เสนอ: "เล่าเป็นภาษาพูดได้เลย OneGov บอกขั้นตอนครบ และพาไปช่องทางทางการ"
- **ช่องว่างใหญ่หลังชิปบนมือถือ** (hero padding-bottom 3rem + story padding-top 5rem): `@media (max-width:62rem){.hero{padding-bottom:var(--space-md)}}`
- **legend ใต้ไทล์** (229, 433–437): ป้ายกับคำอธิบายชิดกันเกินไป `.legend>span{display:inline-flex;align-items:center;gap:var(--space-2xs)}`
- **ไทล์ "ไม่อยู่ในนี้? ถามได้เลย"** (228): ขอบเทาบนพื้นขาวจางเกิน ทำให้เด่นขึ้นตามธีม `box-shadow:none;border:2px dashed oklch(50% 0.21 264 / .45);background:var(--pastel-sky);text-decoration:none`
- **24 ไทล์เปิดพร้อมกัน** (cognitive load: 8+ ตัวเลือก) ถ้ารับการเปลี่ยนพฤติกรรมได้ ให้แสดง 8 ใบแรก + ปุ่ม "ดูอีก 15 เรื่อง"
- **promise-box** (233): คอลัมน์ซ้ายมีที่ว่างใต้ sub ใช้ `align-items:center` ดีกว่า
- **placeholder** (108) สีเดียวกับ label และใหญ่กว่า ผู้สูงอายุอาจเข้าใจว่ามีข้อความพิมพ์ไว้แล้ว ใช้ `color:oklch(56% 0.03 265)` (ยังผ่าน ≥4.5:1 บนขาว)
- **Dark mode**: taste §6.C ถือเป็นข้อบังคับ แต่สำหรับ mockup แนวคิดนี้เลื่อนไปทำทีหลังได้
- **`·`** ใช้ 16 ครั้ง ส่วนใหญ่อยู่ในบรรทัดหน่วยงาน ยอมรับได้ (ไม่เกิน 1 ต่อบรรทัด)

---

## 6. Persona red flags

- **ป้าสมศรี 68 ปี ใช้มือถือ 360px ขยายตัวอักษร**: ที่ 320–360px ปุ่ม "ก ใหญ่" ตกขอบ (P0-1), เบอร์ 1111 กดโทรไม่ได้ (P1-5), ชื่อหน่วยงานใน fan ใช้ตัว xs
- **คุณเอก 35 ปี จะแจ้งไฟถนนดับ**: ชิป "แจ้งปัญหา" ใช้ได้ดี แต่ไทล์สีไม่ได้บอกอะไร ต้องอ่านป้ายทีละใบ (P1-3)
- **ลูกหลานที่ช่วยพ่อแม่ถาม**: ผ่าน ข้อความ "ลูกหลานช่วยถามแทนได้" ใน FAQ ช่วยได้ดี

## 7. ui-ux-pro-max: ผลค้นและการปรับใช้

- `--design-system` แนะนำ "Accessible & Ethical" (กรมท่า + น้ำเงิน, Atkinson Hyperlegible, เลี่ยง motion และ gradient ม่วงชมพู) **ไม่ใช้ตรง ๆ** เพราะ brief ล็อก woowey ไว้แล้ว เก็บมาเฉพาะข้อบังคับ: focus 3–4px (มีแล้ว), tap 44px (มีแล้ว), reduced-motion (มีแล้ว)
- `--domain style` "Claymorphism" (พาสเทล radius 16–24 กดนุ่ม 200ms) ใกล้กับทิศของหน้านี้ เทคนิคที่ยืมมาได้คือ **เงาคู่ ใน+นอก** ให้ไทล์ดูนูนแบบของเล่นนิด ๆ แทนพื้นแบน: `.tile{box-shadow:inset 0 -3px 0 oklch(0% 0 0 / .04),inset 0 1px 0 oklch(100% 0 0 / .7)}` ไม่ต้องใช้ขอบหนา 3–4px เพราะจะดูเป็นแอปเด็ก
- `--domain typography` แนะนำ Noto Sans Thai สำหรับไทย Anuphan + IBM Plex Sans Thai Looped ที่ใช้อยู่ดีกว่าสำหรับผู้สูงอายุ (มีหัว ทำให้อ่านง่าย) **ให้เก็บไว้**
- `--domain ux`: ตัวหนังสือมือถือขั้นต่ำ 16px ตอนนี้ `--text-xs` = 0.82×18 = 14.8px ใช้ใน `.fan small`, `.hot small`, `.photo small`, `.pill-tag` ควรยกขั้นต่ำเป็น `--text-xs:0.9rem` (16.2px) ใน tokens.css บรรทัด 52

## 8. คำถามให้ทีมตัดสิน

1. footer จะเปลี่ยนเป็นสว่างตาม P1-4 หรือเก็บแผ่นมืดไว้เป็นจุดจบที่ตั้งใจ (ถ้าเก็บ อย่างน้อยให้เอาหยดสีเขียวออก)
   ก. เปลี่ยนเป็นพาสเทลสว่าง · ข. เก็บมืดแต่ทำให้สะอาดขึ้น
2. สีไทล์: ก. ผูกกับสถานะ (3 สี) · ข. ผูกกับกลุ่มหน่วยงาน (6 สี) · ค. ไทล์ขาว ใช้พาสเทลแค่ที่ไอคอน
3. แค็ตตาล็อก: ก. แสดงครบ 23 ใบเหมือนเดิม · ข. แสดง 8 ใบ + ปุ่มดูเพิ่ม
