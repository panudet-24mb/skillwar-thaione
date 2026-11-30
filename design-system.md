<!-- Hallmark · design.md (extended) · genre: playful · theme: custom · pre-emit critique: P5 H4 E5 S5 R3 V4 -->
# Design System — ThaiOne "Bright Civic"

ระบบดีไซน์ที่ถอดจากต้นแบบ ThaiOne (`mockup/index.html`) เพื่อนำไปใช้กับโปรเจกต์อื่น
ใช้ได้ทั้งเว็บ แอป และงานที่ต้องดู **สดใส เป็นมิตร แต่น่าเชื่อถือ** แบบบริการสาธารณะหรือแพลตฟอร์มตัวกลาง

**วิธีใช้**
- คัดลอกไฟล์นี้ไปไว้ที่ root ของโปรเจกต์ใหม่ (ถ้าใช้ skill Hallmark ให้ตั้งชื่อเป็น `design.md` แล้ว AI จะอ่านก่อนออกแบบทุกครั้ง)
- คัดลอกบล็อก `tokens.css` ใน [ข้อ 13](#13-exports) ไปใช้เป็นแหล่งค่าเดียว ทุกสีและฟอนต์ในโค้ดต้องอ้าง `var(--…)` ห้ามใส่ค่าตรง
- เปลี่ยนชื่อแบรนด์ มาสคอต และเนื้อหาได้ แต่ให้คงกฎใน [ข้อ 12](#12-do--dont)

---

## 0. System (สำหรับ AI และ Hallmark)

- Genre · playful (post-Linear soft) ผสม public-service trust
- Macrostructure · Marquee Hero แบบมีช่องถามเป็นหัวใจ → story 3 จังหวะ → ผู้ช่วยแบบแท็บ → แคตตาล็อกการ์ด → พาร์ตเนอร์ → FAQ → statement footer
- Theme · custom (vibe: "bright, friendly, pastel ambience, rainbow glow, white cards")
- Axes · light paper / rounded-geometric Thai sans (Anuphan) / cool-chromatic (blue 264 + brand rainbow)
- Nav · N5 floating pill · Footer · Ft5 statement + hotline cards
- CTA voice · Primary: pill น้ำเงิน `--color-blue` ตัวขาว สูง 44px · Secondary: ghost ขาว ขอบใน 1.5px `--color-rule` · คำกริยาเดียวทั้งหน้า "ถาม ThaiOne"
- Motion stance · motion-on: เปิดหน้าครั้งเดียว, ปรากฏตอนเลื่อน, ปากกาไฮไลต์, ริบบิ้น 3D, มาสคอต · ลดการเคลื่อนไหวแล้วเหลือแค่จาง 150–200ms

## 1. แนวคิด

| หลัก | ความหมายในงาน |
|---|---|
| **พื้นขาว สีอยู่ที่จุดเล็ก** | การ์ดที่กดได้และมีหลายใบเรียงกัน (การ์ดบริการ การ์ดในแถบวิ่ง) เป็นสีขาว สีสดอยู่ที่ไอคอนชิป ป้ายสถานะ และแสงรุ้ง (บทเรียนจาก v4: การ์ดบริการพื้นพาสเทลทั้งใบดูจืดและไม่สวย) พื้นพาสเทลใช้ได้กับกล่องเนื้อหาชุดเล็ก 3–4 ใบ (เล่าเรื่อง พาร์ตเนอร์) และกล่องเน้นภายในการ์ด (เอกสาร ยืนยัน สัญญา) |
| **รุ้งคือแบรนด์ แต่เป็นของตกแต่ง** | เส้นรุ้ง 6 สี ใช้กับขอบช่องถาม โลโก้ เส้นคั่น ริบบิ้น 3D และพวงมาลัยมาสคอต ห้ามวางตัวหนังสือบนรุ้ง |
| **บรรยากาศพาสเทล ไม่ใช่การ์ดพาสเทลทุกใบ** | พาสเทลส่วนใหญ่อยู่ในแสงฟุ้งพื้นหลังและพื้นไอคอนเล็ก ๆ ส่วนกล่องพาสเทลใช้เฉพาะจุดตามข้อแรก |
| **บอกด้วยรูปทรงและคำ** | สถานะทุกแบบมีไอคอนและข้อความ ไม่ใช้สีอย่างเดียว |
| **ทุกวัยใช้ได้** | ปุ่มสูงอย่างน้อย 44px, ปรับขนาดตัวอักษรได้, ข้อความ contrast ≥ 4.5:1, มีมาสคอตพูดคุยด้วยเสียง |
| **ภาพเคลื่อนไหวมีหน้าที่** | ขยับเพื่อบอกสถานะหรืออธิบาย ใช้ transform/opacity เป็นหลัก และลดลงเมื่อผู้ใช้เปิดลดการเคลื่อนไหว |
| **ซื่อตรง** | ไม่แต่งตัวเลข ไม่แต่งคำรับรอง ระบุชัดเมื่อเป็นข้อมูลตัวอย่าง |

## 2. สี

ค่า OKLCH เป็นค่าจริง ค่า hex เป็นค่าประมาณสำหรับเครื่องมือที่ไม่รองรับ OKLCH (สีที่เกินขอบเขต sRGB ถูกตัดให้อยู่ในขอบเขต) ค่า contrast วัดบน `--color-paper` เว้นแต่ระบุไว้

### 2.1 สีหลัก

| Token | OKLCH | Hex | ใช้กับ | Contrast |
|---|---|---|---|---|
| `--color-paper` | `99% 0.004 260` | `#fafcff` | พื้นหน้า | — |
| `--color-card` | `100% 0 0` | `#ffffff` | การ์ด แชท แผงต่าง ๆ | — |
| `--color-surface` | `100% 0 0 / 0.92` | — | พื้นกึ่งโปร่ง (ช่องถาม ชิป) | — |
| `--color-ink` | `22% 0.04 265` | `#111a2d` | หัวข้อ เนื้อความหลัก | 16.9:1 |
| `--color-ink-2` | `46% 0.03 265` | `#505869` | คำอธิบาย ข้อความรอง | 6.9:1 (≥ 6.0 บนพาสเทลทุกสี) |
| `--color-rule` | `91% 0.012 265` | `#dde1ea` | เส้นขอบบางสำหรับตกแต่ง | 1.3:1 |
| `--color-rule-strong` | `46% 0.03 265` | `#505869` | ขอบที่ต้องมองเห็น เช่น ขอบช่องกรอกฟอร์ม (ในต้นแบบยังไม่ได้ใช้) | 6.9:1 |
| `--color-blue` | `50% 0.21 264` | `#2154d8` | ปุ่มหลัก ลิงก์ focus ring (`--color-focus`) | 6.2:1 (ตัวขาวบนน้ำเงิน 6.3:1) |
| `--color-blue-2` | `42% 0.2 264` | `#0f3bb7` | hover ของปุ่มหลัก | 8.8:1 (ตัวขาวบนสีนี้ 9.0:1) |
| `--color-dark` | `22% 0.04 265` | `#111a2d` | แถบเมนูลอย ปุ่มรอง การ์ดเน้น | — |
| `--color-dark-2` | `30% 0.045 265` | `#232d45` | hover บนพื้นเข้ม | — |
| `--color-on-dark` | `99% 0.004 260` | `#fafcff` | ตัวหนังสือบนพื้นเข้มและบนปุ่มน้ำเงิน | 16.9:1 บน `--color-dark` |
| `--color-highlight` | `92% 0.12 100` | `#f7e785` | ไอคอนบนกรอบภาพตัวอย่างพื้นเข้ม (`.photo`) | — |

### 2.2 รุ้งของแบรนด์ (Brand glow)

```css
--glow-stops: oklch(62% 0.2 264), oklch(66% 0.2 300), oklch(72% 0.17 350),
              oklch(80% 0.15 60), oklch(86% 0.17 120), oklch(78% 0.12 185), oklch(62% 0.2 264);
```
น้ำเงิน → ม่วง → ชมพู → พีช → เหลืองมะนาว → มิ้นต์ → วนกลับน้ำเงิน ใช้กับ `conic-gradient` และ `linear-gradient` เท่านั้น

ชุดสีริบบิ้น 3D (สว่างกว่าเพื่อให้ดูเรืองบนพื้นขาว): `--gl-1` `#6799ff` · `--gl-2` `#bb91ff` · `--gl-3` `#fc9ac9` · `--gl-4` `#ffc086` · `--gl-5` `#f1ea7e` · `--gl-6` `#74e2c6`

### 2.3 พาสเทล

| สี | พื้น `--pastel-*` | หมึก `--tone-*` | ใช้กับ |
|---|---|---|---|
| lilac | `#f0eaff` | `#6741b1` | แสงฟุ้ง hero, ป้ายเล็กบนแถบเมนู, การ์ดเล่าเรื่อง "ปัญหา" |
| sky | `#d8f4ff` | `#00669b` | hover ปุ่ม ghost, เลขขั้นตอน, ปุ่ม + ของ FAQ |
| pink | `#ffe5f2` | `#a72a68` | แสงฟุ้ง |
| mint | `#d2f9ea` | `#00694f` | กล่องสัญญา (promise) |
| lemon | `#fbf8ca` | `#6f5c00` | แถบแจ้งเตือนบนสุด, กล่องเอกสารที่ต้องเตรียม |
| peach | `#ffe8d6` | `#ab4400` | กล่องยืนยัน, การ์ดเล่าเรื่อง "ผลเสีย" |

class `.t-lilac` … `.t-peach` กำหนดพื้นพาสเทลพร้อมหมึกของสีนั้น ใช้กับจุดไอคอนบนชิป การ์ดเล่าเรื่อง และการ์ดพาร์ตเนอร์ 4 ใบ

หมึก `--tone-*` บนพื้นพาสเทลของตัวเองได้ประมาณ 5.0–6.0:1 (ต่ำสุดคือ peach) ใช้เป็นตัวหนังสือได้

### 2.4 สีหมวดหมู่ (Category accents)

ใช้กับ **ไอคอนชิปบนการ์ดขาว** และขอบตอน hover เท่านั้น ไม่ใช้เป็นพื้นการ์ดทั้งใบ ในต้นแบบเลือก class ให้อัตโนมัติจากชื่อหน่วยงาน (ฟังก์ชัน `catOf`)

| Class | สีไอคอน `--cat-*` | พื้นชิป `--cat-*-bg` | ตัวอย่างหมวด | ไอคอน |
|---|---|---|---|---|
| `c-violet` | `#7447c8` | `#f3eeff` | ทะเบียน บัตรประชาชน | บัตร |
| `c-blue` | `#0462d3` | `#e3f4ff` | ขนส่ง ใบขับขี่ | รถ |
| `c-green` | `#00774b` | `#dcfbe9` | สวัสดิการ สุขภาพ | หัวใจ |
| `c-amber` | `#ae6800` | `#fff0cc` | ภาษี การเงิน | ใบเสร็จ |
| `c-rose` | `#be296a` | `#ffeaf3` | ต่างประเทศ ตม. | โลก |
| `c-orange` | `#c4530f` | `#ffecdc` | พาร์ตเนอร์เอกชน | โล่ / ธนาคาร |
| `c-teal` | `#007984` | `#dcf8fb` | ที่ดิน ธุรกิจ | แผนที่ / กระเป๋า |

amber และ orange บนพื้นชิปของตัวเองได้ 3.9–4.0:1 ผ่านเกณฑ์ไอคอน (3:1) แต่ไม่ผ่านเกณฑ์ตัวหนังสือ (4.5:1) จึงห้ามใช้สองสีนี้กับตัวหนังสือ สีหมวดอื่นบนพื้นชิปได้ 4.6–5.3:1

### 2.5 สถานะ

| สถานะ | หมึก | พื้น | หมึกบนพื้นของตัวเอง | ไอคอน |
|---|---|---|---|---|
| ทำได้ครบ / สำเร็จ | `--color-ok` `#0f6a31` | `--color-ok-bg` `#d0f7d6` | 5.7:1 | วงกลมมีเครื่องหมายถูก |
| ทำได้บางส่วน | `--color-part` `#934f00` | `--color-part-bg` `#ffecc1` | 5.4:1 | วงกลมครึ่งทึบ |
| ต้องไปด้วยตนเอง / ปกติ | `--color-visit` `#454d5e` | `--color-visit-bg` `#e4e8f0` | 6.9:1 | อาคาร |
| ผิดพลาด / ฉุกเฉิน | `--color-danger` `#b3241f` | `--color-sos-bg` `#ffe5e0` | 5.5:1 (บน paper 6.4:1) | — |

### 2.6 ปากกาไฮไลต์และมาสคอต

- ไฮไลต์: `--marker` `#f6e547` (เส้นหลัก) · `--marker-2` `#ffcd3e` (เส้นที่สอง)
- มาสคอต: `--buddy-skin` `#b4c2f2` · `--buddy-skin-2` `#99a8de` · `--buddy-ear` `#f6bfd7` · `--buddy-cheek` `#f996a9` · `--buddy-eye` `#13192d` · `--buddy-mouth` `#a54358`

## 3. ตัวอักษร

```html
<link href="https://fonts.googleapis.com/css2?family=Anuphan:wght@500;600;700&family=IBM+Plex+Mono:wght@500&family=IBM+Plex+Sans+Thai+Looped:wght@400;500;600;700&display=swap" rel="stylesheet">
```

| บทบาท | ฟอนต์ | น้ำหนัก | ใช้กับ |
|---|---|---|---|
| Display | **Anuphan** | 700 | หัวข้อ ชื่อการ์ด ชื่อแบรนด์ |
| Body | **IBM Plex Sans Thai Looped** (แบบมีหัว อ่านง่ายสำหรับผู้สูงอายุ) | 400 / 600 | เนื้อความ ปุ่ม ป้าย |
| Mono | **IBM Plex Mono** | 500 | เลขลำดับ เบอร์โทร เลขอ้างอิง (`tabular-nums`) |

| Token | ค่า | ใช้กับ |
|---|---|---|
| `--fs-root` | `112.5%` (≈18px ตามค่าตั้งของเบราว์เซอร์) | ปุ่ม ก ก ก สลับเป็น `100%` / `112.5%` / `137.5%` |
| `--text-display` | `clamp(2.2rem, 6vw, 4.2rem)` | หัวข้อ hero และ statement footer (line-height 1.25) |
| `--text-2xl` | `clamp(1.75rem, 3.6vw, 2.6rem)` | หัวข้อ section (line-height 1.3) |
| `--text-xl` / `lg` / `md` / `sm` / `xs` | `1.5` / `1.2` / `1` / `0.92` / `0.82rem` | การ์ด เนื้อความ ป้าย (body line-height 1.7) |

**กฎภาษาไทย**
- ไม่ใส่ `letter-spacing` และไม่ใช้ uppercase กับอักษรไทย ส่วนหัวข้อใหญ่ใช้ `-0.01em` ได้
- หัวข้อไม่ใช้ตัวเอียงเด็ดขาด เน้นคำด้วยน้ำหนัก สี หรือปากกาไฮไลต์
- ห่อวลีด้วย `<span class="nw">` (`white-space:nowrap`) และใส่ `<wbr>` ระหว่างคำ เพื่อไม่ให้ตัดกลางคำ บนจอแคบ (`≤40rem`) ให้ `.nw` ใน `h1` และ `h2` กลับเป็น `normal`
- หัวข้อใช้ `text-wrap: balance` และ `overflow-wrap: anywhere; min-width: 0`
- หัวข้อ section เขียน 2 บรรทัด: บรรทัดแรกบอกเรื่อง บรรทัดที่สองเป็นข้อสรุป เช่น "เรื่องที่คนถามบ่อย / ทั้งรัฐและเอกชน"

## 4. ระยะ ขอบมน เงา และ layout

| กลุ่ม | ค่า |
|---|---|
| Spacing (4pt) | `--space-3xs .25` · `2xs .5` · `xs .75` · `sm 1` · `md 1.5` · `lg 2` · `xl 3` · `2xl 5` · `3xl 7` rem |
| Radius | `--radius-sm 10px` (กล่องเล็ก) · `--radius-md 18px` (การ์ด) · `20px` (การ์ดบริการ) · `--radius-lg 28px` (แผงใหญ่) · `38px` (ช่องถาม) · `--radius-pill 999px` (ปุ่ม ชิป ป้าย) |
| Tap target | `--tap 44px` ทุกปุ่ม ชิป และลิงก์ที่กดได้ |
| Measure | `--measure 38rem` สำหรับย่อหน้า |
| `--shadow-card` | `0 1px 0 oklch(100% 0 0/.8) inset, 0 18px 40px -24px oklch(30% .08 265/.35)` |
| `--shadow-btn` | ไฮไลต์ขอบบนด้านใน + เงาขอบล่างด้านใน + เงาฟุ้งสีน้ำเงิน ให้ปุ่มดูนูน |
| Container | `max-width: 74rem; padding: 0 1.5rem` (มือถือ `1rem`) |
| Section | `padding: 5rem 0` (`--space-2xl`) |
| Breakpoints | `62rem`: grid 4 → 2, layout แบบ split → 1 คอลัมน์, เมนูย่อเป็นปุ่ม "เมนู" · `48rem`: การ์ดสายด่วน 4 → 2 · `40rem`: ระยะขอบ 1rem, แถบเมนูขึ้นบรรทัดใหม่และซ่อน CTA, มาสคอตเล็กลง · `36rem`: การ์ดกลุ่มผู้ใช้และพาร์ตเนอร์ → 1 · `30rem`: การ์ดบริการ → 1 |
| Grid | การ์ดบริการ 4 / 2 / 1 คอลัมน์ ทุก track ใช้ `minmax(0,1fr)` |

## 5. Components

### 5.1 ปุ่ม

| แบบ | หน้าตา | ใช้เมื่อ |
|---|---|---|
| Primary | พื้น `--color-blue` ตัวขาว pill + `--shadow-btn` hover `--color-blue-2` | การกระทำหลักของแต่ละส่วน (1 ปุ่มต่อจุด) |
| Dark | พื้น `--color-dark` | CTA บนแถบเมนู ปุ่มเลือกที่ active |
| Ghost | พื้นขาวกึ่งโปร่ง ขอบใน `1.5px --color-rule` hover `--pastel-sky` | การกระทำรอง |

ทุกปุ่ม: `min-height: 44px`, ป้ายบรรทัดเดียว (`white-space: nowrap`), กดแล้วยุบ `scale(.96)` 150ms, ใช้ไอคอน SVG ชุดเดียว stroke 2 ที่มีขนาด `1.15em`
ข้อยกเว้นเดียว: บนจอ ≤ 40rem ปุ่มในกลุ่ม `.acts` ยอมให้ตัดบรรทัดเพื่อไม่ให้ล้นจอ ถ้าเป็นไปได้ให้เขียนป้ายให้สั้นลงแทน

### 5.2 ขอบรุ้ง (Rainbow ring) — ลายเซ็นของแบรนด์

ใช้กับ **จุดเดียวที่สำคัญที่สุด** ของหน้า (ช่องถามใน hero) และ CTA ปิดท้าย
```css
@property --ang { syntax: "<angle>"; inherits: false; initial-value: 0deg; }
@keyframes spin { to { --ang: 360deg; } }
.ring { position: relative; isolation: isolate; }
.ring::before { content: ""; position: absolute; inset: -2px; border-radius: inherit; z-index: -1;
  background: conic-gradient(from var(--ang), var(--glow-stops)); }
.ring::after { content: ""; position: absolute; inset: -14px; border-radius: inherit; z-index: -2;
  background: conic-gradient(from var(--ang), var(--glow-stops)); filter: blur(26px); opacity: .32;
  transition: opacity var(--duration-fast) var(--ease-out); }
.ring.first:focus-within::before { animation: spin 1400ms var(--ease-in-out) 1; } /* หมุนรอบเดียวเมื่อ focus ครั้งแรก (JS ลบ class first หลังจากนั้น 1.5 วินาที) */
.ring:focus-within::after { opacity: .5; }
.composer:focus-within form { box-shadow: 0 0 0 3px var(--color-focus); }      /* focus ที่วัดได้จริง 6.2:1 */
.cta-ring::before, .cta-ring::after { animation: none; }
.cta-ring.in::before { animation: spin 1600ms var(--ease-in-out) 200ms 1; }   /* CTA ปิดท้าย: หมุนรอบเดียวเมื่อเลื่อนมาถึง */
@media (prefers-reduced-motion: reduce) { .ring:focus-within::before, .cta-ring.in::before { animation: none !important; } }
```

### 5.3 ช่องถาม (Composer)

พื้น `--color-surface` + `backdrop-filter: blur(8px)`, มุม 38px (ซ้อนกับปุ่มส่งวงกลม 48px ได้พอดี), label เล็กด้านบน, textarea ตัว `--text-lg`, แถบล่างมีปุ่มไอคอนกลม 44px (ไมค์ รูป ตำแหน่ง) และปุ่มส่งสีน้ำเงิน, ใต้ช่องมีข้อความช่วย (`aria-live`) และชิปตัวอย่างคำถาม

### 5.4 ชิป (Chip)

pill ขาว ขอบใน `1.5px --color-rule`, ซ้ายมีจุดไอคอน 32px พื้นพาสเทล (`.dot.t-sky` …), สูง 44px, hover ลอยขึ้น 2px (เฉพาะเมาส์)

### 5.5 ป้ายสถานะ (Status badge)

```html
<span class="st st-ok"><svg class="i"><use href="#i-ok"/></svg>ออนไลน์ได้ครบ</span>
```
`font-size: var(--text-sm); font-weight: 600; padding: .25em .7em; border-radius: 999px` ทุกป้ายมีไอคอนและคำ

### 5.6 การ์ดบริการ (Service card)

```css
.tile { background: var(--color-card); border-radius: 20px; padding: var(--space-md);
  box-shadow: 0 1px 2px oklch(22% .04 265/.05), 0 12px 28px -22px oklch(22% .04 265/.4), inset 0 0 0 1px var(--color-rule); }
.tile:active { transform: scale(var(--scale-small)); }
.ico { width: 40px; height: 40px; border-radius: 12px; display: grid; place-items: center;
  background: var(--tone-bg); color: var(--tone); box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--tone) 14%, transparent); }
.c-blue { --tone: var(--cat-blue); --tone-bg: var(--cat-blue-bg); }  /* ฯลฯ ตามตาราง 2.4 */
@media (hover: hover) and (pointer: fine) {
  .tile:hover { transform: translateY(-3px);
    box-shadow: 0 1px 2px oklch(22% .04 265/.05), 0 22px 44px -26px color-mix(in oklch, var(--tone) 70%, transparent),
                inset 0 0 0 1.5px color-mix(in oklch, var(--tone) 40%, var(--color-rule)); } }
```
โครง: แถวบน = ไอคอนชิป + ชื่อหน่วยงานตัวเล็ก → ชื่อบริการ (Anuphan `--text-lg`) → หมายเหตุสั้น เช่น "เฉพาะช่วงเปิดรับ" → แถวล่าง = ป้ายสถานะ + ลิงก์ "ถามเรื่องนี้ →" การ์ดสุดท้ายพื้นโปร่ง ขอบในเส้นทึบ 2px สี `--color-rule` ตัวหนังสือสีน้ำเงิน "ไม่อยู่ในนี้? ถามได้เลย"

### 5.7 แถบเมนูลอย (Floating pill nav)

pill สีเข้ม `--color-dark` ลอย `sticky; top: 1rem` เงาฟุ้ง, โลโก้เป็นสี่เหลี่ยมมุมมน 26px ไล่สี `conic-gradient(from 200deg, var(--glow-stops))` + ชื่อแบรนด์ Anuphan, ด้านขวามีตัวเลือกขนาดตัวอักษร "ก ก ก" (pill ขาว ปุ่มที่เลือกเป็นพื้นเข้ม) และ CTA สีเข้ม, จอ < 62rem เมนูย่อเป็นปุ่ม "เมนู" (`aria-expanded`, ปิดด้วย Esc)

### 5.8 Segmented switch

pill ขาวขอบใน 1.5px ปุ่มที่เลือกเป็นพื้นเข้มตัวขาว (`aria-pressed`) ใช้เลือกกลุ่มผู้ใช้ เช่น ประชาชน / Foreigner / ธุรกิจ / หน่วยงานรัฐ ข้อความด้านล่างเปลี่ยนแบบจาง + blur 2px 150ms

### 5.9 การ์ดคำตอบ (Answer card)

การ์ดขาว `--radius-md` → หัวการ์ด (avatar รุ้ง + ชื่อผู้ช่วย + ป้ายสถานะ) → ชื่อเรื่อง `--text-xl` → ขั้นตอนเป็นวงกลมเลข 2rem พื้น `--pastel-sky` เลข `--color-blue` คั่นเส้นประ → กล่องเอกสารพื้น `--pastel-lemon` แต่ละแถวเป็น checkbox ที่กดได้ทั้งแถวสูง 44px (ช่องติ๊ก 1.25rem, `accent-color: var(--color-blue)`) → ปุ่ม → แถว meta เล็ก (เบอร์หน่วยงาน แหล่งข้อมูล วันที่ตรวจ ลิงก์ "แจ้งว่าคำตอบไม่ถูกต้อง")

### 5.10 การ์ดเล่าเรื่อง 3 จังหวะ

ปัญหา (`--pastel-lilac`) → ผลเสีย (`--pastel-peach`) → ทางออก (**พื้น `--color-dark`** + เส้นรุ้ง 4px ด้านล่างที่วาดจากซ้ายไปขวาตอนเลื่อนมาถึง), มุม `--radius-lg`, ป้ายเลข `01 / 03` ฟอนต์ mono

### 5.11 แผงยินยอม (Consent card)

การ์ดขาวมุม 28px: หัวเรื่อง → "บริษัท … ขอข้อมูลต่อไปนี้" → รายการ checkbox พร้อมแหล่งข้อมูลตัวเล็ก (จาก ThaID / จากกรม…) → ปุ่ม "ยินยอมและส่ง" + "ไม่ยินยอม" → บรรทัดเล็ก "ดูและถอนความยินยอมได้ที่ ข้อมูลของฉัน"

### 5.12 FAQ

`<details>` การ์ดขาวขอบใน 1px, `summary` สูง 3.4rem, ปุ่ม + วงกลมพื้น `--pastel-sky` หมุน 45° เมื่อเปิด, เนื้อหาเปิดด้วย `::details-content` (height + opacity 250ms)

### 5.13 Footer แบบ statement

หัวข้อซ้ำกับ hero ตัว `--text-display` + ปากกาไฮไลต์ (ปาดเมื่อเลื่อนมาถึง หน่วง 350ms และ 950ms), ปุ่ม primary ในขอบรุ้ง + ghost, การ์ดสายด่วน 4 ใบเป็น `<a href="tel:…">` (4 คอลัมน์ ≤ 48rem เหลือ 2, เบอร์ฉุกเฉินพื้น `--color-sos-bg` ขอบใน 1.5px `--color-danger`), wordmark ตัวใหญ่ไล่สีรุ้ง opacity .3, พื้นมีแสงพาสเทลฟุ้ง

### 5.14 ปากกาไฮไลต์ (Marker) — คำสำคัญในหัวข้อ

ใช้ได้ **1 คำต่อหัวข้อ** และไม่เกิน 2 จุดต่อหน้า
```html
<!-- ครั้งเดียวในหน้า -->
<svg width="0" height="0" style="position:absolute" aria-hidden="true">
  <filter id="rough" filterUnits="userSpaceOnUse" x="-12" y="-24" width="144" height="78">
    <feTurbulence type="fractalNoise" baseFrequency="0.8 0.05" numOctaves="2" seed="7" result="n"/>
    <feDisplacementMap in="SourceGraphic" in2="n" scale="2.6" xChannelSelector="R" yChannelSelector="G"/></filter></svg>
<!-- ในหัวข้อ -->
<span class="mark">จบที่<svg class="marker m1" viewBox="-14 -8 148 46" preserveAspectRatio="none" aria-hidden="true" focusable="false"><path d="M4 17 C 30 12.5, 72 19.5, 116 13.5"/></svg><svg class="marker m2" viewBox="-14 -8 148 46" preserveAspectRatio="none" aria-hidden="true" focusable="false"><path d="M110 18.5 C 78 21, 40 16.5, 10 20"/></svg></span>
```
```css
.mark { position: relative; z-index: 0; display: inline-block; }
.marker { position: absolute; left: calc(-0.1em - (100% + 0.22em) * 0.11667); top: 0.4667em;
  width: calc((100% + 0.22em) * 1.2333); height: 0.7667em; z-index: -1; overflow: visible; pointer-events: none;
  clip-path: inset(0 100% 0 0); }
.marker path { fill: none; stroke: var(--marker); stroke-width: 24; stroke-linecap: round; stroke-linejoin: round; filter: url(#rough); opacity: .95; }
.marker.m2 { clip-path: inset(0 0 0 100%); }
.marker.m2 path { stroke: var(--marker-2); stroke-width: 13; opacity: .6; }
.marker.m1 { animation: wipe 700ms var(--ease-in-out) 620ms forwards; }   /* ปาดซ้ายไปขวา */
.marker.m2 { animation: wipe 460ms var(--ease-in-out) 1240ms forwards; }  /* ปาดย้อนกลับ */
@keyframes wipe { to { clip-path: inset(0 0 0 0); } }
@media (prefers-reduced-motion: reduce) { .marker { animation: none; clip-path: none; } }
```
ข้อควรระวัง: บรรทัดที่มีปากกาไฮไลต์ห้ามใช้ animation ที่มี `filter: blur` กับ element แม่ เพราะใน Chrome จะทำให้เส้นไม่วาดใหม่

### 5.15 แชทวิดเจ็ตกับมาสคอต

- ปุ่มมาสคอตลอยมุมขวาล่าง `128×140px` (มือถือ `104×114px`) มีเงาวงรีใต้เท้าที่หดและขยายตามจังหวะลอย
- บับเบิลทักทายมุมโค้ง `18px 18px 6px 18px` ขึ้นหลังเปิดหน้า 3.2 วินาที ครั้งเดียวต่อ session (`sessionStorage`) พร้อมมาสคอตโบกงวง
- แผงแชท `min(384px, 100vw − 2rem)` สูง `min(580px, 100dvh − 190px)` (จอ ≤ 40rem สูง `min(620px, 100dvh − 150px)`) มุม 28px
  - เปิดออกมาจากตัวมาสคอต: `transform-origin: 100% 100%` จาก `translateY(8px) scale(.96)` เปิด 250ms ปิด 150ms
  - หัวแผงมีเส้นรุ้ง 2px ด้านล่าง
- บับเบิลผู้ใช้เป็นพื้นเข้ม มุมโค้ง `18 18 6 18` ส่วนบับเบิลบอตเป็นพื้นขาวขอบบาง มุมโค้ง `18 18 18 6`
- ตัวหนังสือของบอตค่อย ๆ ขึ้นทีละคำ (ตัดคำด้วย `Intl.Segmenter('th')`, เหลื่อมกันคำละ 26ms)
- หัวข้อด่วนเป็นแถบเลื่อนแนวนอน ช่องพิมพ์เป็น pill พร้อมปุ่มไมค์และปุ่มส่ง
- ปุ่มไมค์ขณะฟังเป็นสีแดงพร้อมวงเรืองแสง ปุ่มเสียงเป็นแบบกดค้าง (`aria-pressed`)

## 6. Motion

### 6.1 Tokens

| Token | ค่า | ใช้กับ |
|---|---|---|
| `--duration-stagger` | 40ms | เหลื่อมแต่ละชิ้น (รวมไม่เกิน ~300ms) |
| `--duration-micro` | 80ms | หน่วงเพื่อเรียงจังหวะ |
| `--duration-quick` | 150ms | ปิด, กดปุ่ม, hover |
| `--duration-fast` | 250ms | เปิด, แท็บ, ข้อความแชท |
| `--duration-medium` | 350ms | การ์ดย้ายที่ตอนกรอง |
| `--duration-slow` | 400ms | ชิ้นที่ทยอยขึ้นตอนโหลด, การ์ดคำตอบและขั้นตอน |
| `--duration-very-slow` | 500ms | ช่วงเน้น เช่น หัวข้อ hero และเครื่องหมายถูกตอนสำเร็จ |
| `--ease-smooth-out` | `cubic-bezier(.22,1,.36,1)` | เปิด/ปิดพื้นผิว, เลื่อน |
| `--ease-out` | `cubic-bezier(.23,1,.32,1)` | ตอบสนองการกด |
| `--ease-in-out` | `cubic-bezier(.77,0,.175,1)` | การวาด การเคลื่อนบนจอ |
| `--distance-*` | 4 / 8 / 12 / 30px | ระยะเลื่อนตามความสำคัญ |
| `--scale-press` / `medium` / `small` | .96 / .97 / .98 | กด / dropdown / tooltip |
| `--blur-small` / `medium` / `large` | 2 / 3 / 8px | สลับข้อความ / หัวข้อ / ความสำเร็จ |

### 6.2 รูปแบบที่ใช้

| รูปแบบ | ค่า | หมายเหตุ |
|---|---|---|
| หัวข้อ hero ลอยขึ้นจากเบลอ | 500ms, เลื่อน 12px, เบลอ 3px→0, บรรทัดเหลื่อม 80ms | ครั้งเดียวตอนโหลด |
| ปากกาไฮไลต์ | 700ms + 460ms (ข้อ 5.14) | |
| ชิป/คำโปรยทยอยขึ้น | 400ms, เหลื่อม 40ms, เริ่ม 160–360ms | `animation-fill-mode: backwards` (ห้ามใช้ `both` เพราะค่าสุดท้ายจะทับ hover) |
| กดปุ่ม | `scale(.96)` 150ms | ทุก element ที่กดได้ |
| hover ยก | การ์ด −3px, ชิป −2px | เฉพาะ `(hover:hover) and (pointer:fine)` |
| แถบเมนูมีเงาเมื่อเลื่อน | opacity เงา 250ms | บอกสถานะ |
| เมนูมือถือ | เปิด 250ms / ปิด 150ms, `scale(.97)` + เลื่อน 4px จากมุมบนซ้ายของเมนู | |
| ส่วนต่าง ๆ ปรากฏตอนเลื่อน | 600ms, เลื่อนขึ้น 30px (`--distance-large`), เหลื่อม 60ms (สูงสุด 6 ชิ้น) | ครั้งเดียว ไม่มี blur |
| ข้อความในแชทตัวอย่าง | 250ms, `scale(.98)` + เลื่อน 8px + blur 2px จากมุมของบับเบิล | ข้อความแรกขึ้นทันที ที่เหลือห่างกัน 300ms |
| ข้อความในแชทมาสคอต | 250ms, `scale(.98)` + เลื่อน 6px, คำตอบของมาสคอตขึ้นทีละคำ (240ms เหลื่อมคำละ 26ms) | |
| แท็บ / การกรองการ์ด | View Transitions API 250 / 350ms, การ์ดที่หายไปจางและย่อเหลือ .96 ใน 150ms | ตั้งชื่อ `view-transition-name` เฉพาะตอนใช้, กันค้าง 300ms |
| สำเร็จ | กล่อง `scale(.97)` + blur 8px → ปกติ 500ms แล้ววาดเครื่องหมายถูก | |
| FAQ | `::details-content` height + opacity 250ms | |
| แถบการ์ดวิ่ง (marquee) | 60s / 70s linear สวนทาง | หยุดเมื่อชี้หรือ focus |
| placeholder พิมพ์เอง | 60ms/ตัว ลบ 22ms/ตัว ค้าง 1.8s | หยุดเมื่อ focus หรือมีข้อความ |
| แสงพื้นหลังลอย | 22–30s ease-in-out alternate | รอบช้ากว่า 0.2Hz |

### 6.3 กฎ

- ใช้ `transform` `opacity` (และ `clip-path` `filter` ≤ 8px) เท่านั้น ห้าม `transition: all` และห้าม `scale(0)`
- UI ทั่วไปไม่เกิน 300ms ปิดเร็วกว่าเปิด
- การกระทำจากคีย์บอร์ดไม่ต้องมีแอนิเมชัน เช่น ใช้ลูกศรเปลี่ยนแท็บแล้วข้อความขึ้นทันที
- `prefers-reduced-motion: reduce`: เหลือแค่จาง 150–200ms ไม่มีการเคลื่อนที่, ไม่โหลดฉาก 3D พื้นหลัง (ใช้แสงพาสเทล CSS แทน), มาสคอตอยู่นิ่ง
- อะไรที่ขยับเองนานกว่า 5 วินาทีต้องหยุดได้ (WCAG 2.2.2) ต้นแบบนี้เอาปุ่มหยุดออกตามที่ขอ ถ้าจะใช้กับหน่วยงานรัฐควรใส่ตัวเลือกหยุดในเมนูหรือ footer

## 7. 3D และ WebGL

### 7.1 ริบบิ้นไหมพื้นหลัง hero (Three.js)

- โหลด `https://cdn.jsdelivr.net/npm/three@0.187.0/+esm` (ไฟล์เดียว 754KB ก่อนบีบอัด ส่งจริงประมาณ 157KB แบบ brotli หรือ 193KB แบบ gzip) หลังหน้าแสดงเสร็จ (`load` + `requestIdleCallback`)
- ต้องมี WebGL2 ถ้าไม่มี หรือผู้ใช้เปิดลดการเคลื่อนไหว ใช้แสงพาสเทล CSS แทน
- canvas ทับเต็ม hero `z-index:-1` จางเข้า 900ms มี mask จางบนและล่าง และมีวงรีสีกระดาษจาง (`hero-veil`) หลังหัวข้อ ให้ตัวหนังสือยังอ่านชัด
- กล้อง `PerspectiveCamera(35)` ห่าง 14 ฉากมีริบบิ้น 3 เส้นกับประกายลอย 90 จุด
- ริบบิ้นสร้างจาก `PlaneGeometry(1, 1, 300, 20)` ยาว `uLen = 14` แล้วคำนวณตำแหน่งใหม่ใน vertex shader คือคลื่น sin + simplex noise + บิดตัว แล้วคำนวณ normal จากผลต่างจุดใกล้กัน (finite difference) ต้องตั้ง `mesh.frustumCulled = false` เพราะตำแหน่งจริงคำนวณใน shader
- จอกว้างน้อยกว่า 640px: ปิด antialias, DPR สูงสุด 1.25, ประกาย 40 จุด, ริบบิ้น 160 × 10 ช่อง (จอใหญ่ DPR สูงสุด 1.5)
- สีมาจาก `--gl-1…6` แปลงเป็น sRGB ผ่าน canvas 1px
- แสง: diffuse เบา (มืดลงสุด 14%) + specular + fresnel สีขาว ขอบและปลายจาง
- แต่ละเส้นผูกกับตำแหน่ง element ในหน้า ทำให้ขนาดเป็นพิกเซลเท่ากันทุกจอ:

| เส้น | ผูกกับ | z | หมุน | amp | width | twist | phase | shift | alpha |
|---|---|---|---|---|---|---|---|---|---|
| หลัก | ช่องถาม (−70px) | 0 | −0.13 | 0.9 | 1.9 | 0.32 | 0 | 0 | 0.8 |
| รอง | ชิป (+40px) | −1.4 | 0.08 | 0.7 | 1.35 | 0.46 | 2.1 | 0.33 | 0.62 |
| หลัง | หัวข้อ (−40px) | −4.5 | 0.04 | 0.85 | 2.8 | 0.2 | 4.2 | 0.66 | 0.4 |

- กล้องขยับตามเมาส์แบบหน่วง (lerp 0.035) และริบบิ้นนูนขึ้นบริเวณใต้เมาส์
- หยุดวาดเมื่อเลื่อนพ้น hero หรือสลับแท็บ
- shader ฉบับเต็มอยู่ใน [ภาคผนวก A](#ภาคผนวก-a--shader-ริบบิ้น)

### 7.2 มาสคอต (ตัวอย่าง: ลูกช้าง "น้องวัน")

สร้างจากรูปทรงพื้นฐานทั้งหมด ไม่ต้องใช้ไฟล์โมเดล วัสดุแบบตุ๊กตาไวนิล:
`MeshPhysicalMaterial({ roughness: .42, clearcoat: .45, clearcoatRoughness: .35, sheen: .4 })`
แสง: `HemisphereLight` (ขาว/ม่วงอ่อน) + key light อุ่นด้านซ้ายบน + rim light สีน้ำเงินจากด้านหลัง กล้อง fov 27 ห่าง 10 renderer แยกจากริบบิ้น จำกัด DPR ไว้ที่ 2

| ชิ้น | สร้างจาก |
|---|---|
| หัว | ทรงกลม r1 ยืด (1.06, .95, .95) + โดมหน้าผาก |
| หู | ทรงกลมแบน (r .64, หนา .2) + ด้านในสีชมพู หมุนรอบจุดหมุนเพื่อกระพือ |
| ตา | ทรงกลมเงาสีเข้ม + จุดสะท้อนสีขาว 2 จุด กะพริบทุก 2–5 วินาที |
| งวง | ทรงกลม 20 ลูกเล็กลงไล่จาก .26 ถึง .125 วางตามเส้นโค้งที่คำนวณทุกเฟรม (ค่าความโค้งเปลี่ยนตามอารมณ์) |
| ปาก | ครึ่งวงแหวน (ยิ้ม) สลับกับวงรีตอนพูด |
| ตัวและขา | ทรงกลม + capsule 4 ขา |
| แก้ม | ทรงกลมแบนสีชมพู 2 ข้าง |
| พวงมาลัย | ลูกปัด 18 ลูก สลับมะลิขาวกับสีรุ้ง + จี้สีไฮไลต์ เรืองแสงตอนฟังหรือพูด |

| สถานะ (event `buddy:state`) | ท่าทาง |
|---|---|
| idle | ลอยขึ้นลงรอบละประมาณ 4 วินาที, หายใจ, กระพือหูทุก 4.6 วินาที, แกว่งงวง, มองตามเมาส์ |
| hover | หูกาง งวงยกเล็กน้อย |
| happy / wave | กระโดดพร้อมยืดหด 0.9s ชูงวงโบก |
| think | เงยหน้า เอียงคอ ตามองขึ้น |
| talk | ขยับปากประมาณ 4 ครั้งต่อวินาที พยักหน้า หูกระพือเร็ว พวงมาลัยเรืองเบา ๆ |
| listen | หูกางไปข้างหน้า พวงมาลัยเรืองเป็นจังหวะ |

ถ้าเครื่องโหลด 3D ไม่ได้ ให้ใช้ SVG หน้าช้างแบนที่ใช้สีชุดเดียวกันแทน และแชทยังทำงานได้

### 7.3 เสียงของมาสคอต

- ข้อความที่มาสคอตพูดเป็นข้อความตายตัว จึงสร้างไฟล์เสียงไว้ล่วงหน้าด้วย ElevenLabs (`eleven_v3`, ส่ง `language_code` เป็น `th` เมื่อข้อความมีอักษรไทย) ผ่านสคริปต์ `mockup/tools/elevenlabs_tts.py`
- หน้าเว็บโหลดไฟล์ `assets/voice/voices.js` ที่ map ข้อความเข้ากับไฟล์ mp3
- ถ้าไม่มีไฟล์เสียงของข้อความนั้น ให้ใช้ Web Speech API แทน
- ห้ามใส่ API key ในหน้าเว็บ ให้เก็บใน `.env` ที่ไม่ขึ้น git
- free plan ใช้เสียงไทยจากคลังเสียงผ่าน API ไม่ได้ จึงต้องใช้เสียง premade
- เงื่อนไขของ free plan: ไฟล์ที่สร้างตอนไม่มีแผนเสียเงินใช้เชิงพาณิชย์ไม่ได้ แม้จะอัปเกรดภายหลัง และต้องให้เครดิต ElevenLabs เมื่อเผยแพร่ ([ElevenLabs Help Center](https://elevenlabs.io/docs/help-center/legal/can-i-publish-the-content-i-generate-on-the-platform)) ถ้าจะใช้งานจริงให้อัปเกรดแผนแล้วสร้างไฟล์ใหม่ทั้งหมด

## 8. ภาพประกอบ

- สร้างด้วย ChatGPT (GPT Image) ผ่าน Codex `$imagegen` ให้ GPT สร้างภาพอย่างเดียว ไม่ให้เขียนไฟล์อื่น
- สไตล์: ภาพถ่ายจริงแนว editorial แสงธรรมชาติ บรรยากาศพาสเทล (ม่วงอ่อน ฟ้า มิ้นต์ เหลือง พีช) ระยะชัดตื้น เลนส์ประมาณ 35–50mm
- คน: คนไทยหลายวัย และชาวต่างชาติเมื่อเกี่ยวข้อง สีหน้าเป็นธรรมชาติ ไม่ยิ้มแบบภาพสต็อก
- ห้ามมีตัวหนังสือ ตัวเลข โลโก้ ตราครุฑ ธง ลายน้ำ คนดัง หรือเครื่องแบบที่มีเครื่องหมาย หน้าจอในภาพแสดงได้แค่รูปทรงพาสเทลนามธรรม
- ถ้ามีผลิตภัณฑ์ที่ปรากฏซ้ำ (เช่น ตู้บริการ) ให้บรรยายหน้าตาแบบเดียวกันในทุก prompt
- ส่งออก 1536×1024 แล้วทำ WebP 640 และ 1200px ใส่ `<picture>` + `srcset` กำหนด `width/height` ใช้ `loading="lazy"` นอกจอแรก แสดงในกรอบมุม 18–28px ที่ซูม 1.04 ตอน hover
- prompt ต้นแบบอยู่ที่ `mockup/assets/IMAGE_BRIEF.md`

## 9. ภาษาและน้ำเสียง

- ภาษาพูดสุภาพ ประโยคสั้น ไม่ใช้ศัพท์ราชการหรือศัพท์เทคนิคเมื่อไม่จำเป็น
- มาสคอตลงท้ายด้วย "ค่ะ/นะคะ" แสดงความรู้สึกตามเรื่อง เช่น "ยินดีด้วยนะคะ" (แจ้งเกิด) หรือ "เสียใจด้วยนะคะ" (แจ้งตาย) แล้วถามต่อทีละข้อ
- CTA ใช้คำกริยาเดียวกันทั้งหน้า เช่น "ถาม ThaiOne" ส่วนลิงก์บนการ์ดใช้ "ถามเรื่องนี้ →"
- บอกข้อจำกัดตรง ๆ เช่น "ยังไม่เปิดใช้ในต้นแบบ", "ยังไม่ตรวจกับหน่วยงาน", "ไม่ขอรหัสผ่าน", "คุณกดยืนยันเอง"
- ทุกคำตอบมีแหล่งข้อมูล เบอร์ติดต่อ และช่องแจ้งว่าคำตอบผิด
- ตัวเลขต้องมีที่มา ถ้าไม่มีให้ใส่ "—" หรือ "ตัวเลขรอยืนยัน"

## 10. Accessibility

- ข้อความทุกคู่สีผ่าน 4.5:1 และไอคอนกับขอบที่สื่อความหมายผ่าน 3:1 ยกเว้น `--color-rule` ซึ่งใช้ตกแต่งเท่านั้น ถ้าขอบเป็นสิ่งเดียวที่บอกว่าตรงนั้นคือช่องกรอก ให้ใช้ `--color-rule-strong` (ต้นแบบยังใช้ `--color-rule` ที่ช่องพิมพ์ของแชท ควรแก้ก่อนใช้จริง)
- `:focus-visible { outline: 3px solid var(--color-focus); outline-offset: 3px }` element ที่อยู่บนพื้นเข้ม เช่น ในแถบเมนู ให้เปลี่ยน outline เป็น `--color-on-dark` เพราะน้ำเงินบนพื้นเข้มได้แค่ 2.7:1
- ปุ่มทุกอันสูงอย่างน้อย 44px ป้ายปุ่มอยู่บรรทัดเดียว (ข้อยกเว้นดูข้อ 5.1)
- ขนาดตัวอักษรตั้งเป็นเปอร์เซ็นต์ ให้ตามค่าที่ผู้ใช้ตั้งในเบราว์เซอร์ และมีปุ่ม ก ก ก
- แท็บใช้ roving tabindex ปุ่มลูกศร Home End, เมนูและแชทปิดด้วย Esc แล้วคืน focus ให้ปุ่มที่เปิด, ข้อความที่เปลี่ยนเองใช้ `aria-live="polite"` และแชทใช้ `role="log"`
- หลังปุ่มถูกแทนด้วยข้อความ (เช่น ส่งแล้ว) ให้ย้าย focus ไปที่ข้อความใหม่
- `section[id] { scroll-margin-top: 150px }` เผื่อความสูงแถบเมนู
- ไม่ล้นแนวนอนที่ 320px: ใส่ `overflow-x: clip` ที่ `html` และ `body`

## 11. โครงหน้า (Page rhythm) ที่ใช้ได้ดี

1. แถบแจ้งเตือนบนสุด (ถ้าเป็นต้นแบบ) พื้น `--pastel-lemon`
2. Hero: หัวข้อ 2 บรรทัดพร้อมปากกาไฮไลต์ → segmented switch → คำโปรย → ช่องถามขอบรุ้ง → ชิป → แถบการ์ดวิ่ง 2 แถว (พื้นหลังเป็นริบบิ้น 3D)
3. เล่าเรื่อง 3 จังหวะ
4. กลุ่มผู้ใช้ 4 ใบพร้อมภาพจริง
5. Split: ข้อความกับขั้นตอน ↔ แผงตัวอย่าง (เช่น consent)
6. ผู้ช่วยแบบแท็บแนวตั้ง ↔ หน้าต่างแชทตัวอย่าง
7. บริการแบบภาพใหญ่ 1 ภาพคู่กับภาพเล็ก 2 ภาพ (figcaption เป็นการ์ดลอย)
8. แคตตาล็อกการ์ดพร้อมตัวกรอง → ส่วนชุมชนหรือข้อมูล → การ์ดพาร์ตเนอร์ 4 ใบ → กล่องสัญญา → FAQ → statement footer

## 12. Do / Don't

| ทำ | ไม่ทำ |
|---|---|
| การ์ดบริการขาว สีอยู่ที่ไอคอนชิปและป้าย | การ์ดบริการหรือการ์ดที่กดได้เป็นพื้นพาสเทลทั้งใบ |
| รุ้งที่ขอบ เส้น โลโก้ และ 3D | หัวข้อไล่สี (`background-clip:text`) และตัวหนังสือบนรุ้ง (ยกเว้น wordmark ตกแต่งใน footer ที่ใส่ `aria-hidden="true"`) |
| ไอคอน SVG ชุดเดียว stroke 2 | emoji แทนไอคอน |
| ภาพจริงในกรอบเรียบ | กรอบ browser หรือมือถือปลอม |
| ปากกาไฮไลต์ 1 คำ | ตัวเอียงในหัวข้อ, ป้ายหัว section (eyebrow) ทุก section |
| ตัวเลขที่มีแหล่ง | ตัวเลขหรือคำรับรองที่แต่งขึ้น, กล่อง "สถานะระบบ ปกติ" ปลอม |
| แอนิเมชันครั้งเดียวที่มีความหมาย | ของขยับวนตลอดโดยไม่มีหน้าที่, bounce บนปุ่ม |
| hover เฉพาะเมาส์ | hover ที่ค้างบนจอสัมผัส |
| สถานะ = ไอคอน + คำ + สี | สถานะด้วยสีอย่างเดียว, สีแดงกับเรื่องที่ไม่ใช่ข้อผิดพลาด |

## 13. Exports

### tokens.css (แหล่งค่าเดียว)

```css
:root{
  --color-paper: oklch(99% 0.004 260);  --color-card: oklch(100% 0 0);  --color-surface: oklch(100% 0 0 / 0.92);
  --color-ink: oklch(22% 0.04 265);  --color-ink-2: oklch(46% 0.03 265);
  --color-rule: oklch(91% 0.012 265);  --color-rule-strong: oklch(46% 0.03 265);
  --color-blue: oklch(50% 0.21 264);  --color-blue-2: oklch(42% 0.2 264);  --color-focus: oklch(50% 0.21 264);
  --color-dark: oklch(22% 0.04 265);  --color-dark-2: oklch(30% 0.045 265);  --color-on-dark: oklch(99% 0.004 260);
  --color-highlight: oklch(92% 0.12 100);
  --glow-stops: oklch(62% 0.2 264), oklch(66% 0.2 300), oklch(72% 0.17 350), oklch(80% 0.15 60), oklch(86% 0.17 120), oklch(78% 0.12 185), oklch(62% 0.2 264);
  --gl-1: oklch(70% 0.17 264); --gl-2: oklch(74% 0.16 300); --gl-3: oklch(80% 0.13 350);
  --gl-4: oklch(86% 0.11 60);  --gl-5: oklch(92% 0.13 105); --gl-6: oklch(84% 0.11 175);

  --pastel-lilac: oklch(95% 0.035 295); --pastel-pink: oklch(95% 0.035 350); --pastel-mint: oklch(95% 0.045 170);
  --pastel-lemon: oklch(97% 0.06 105);  --pastel-sky: oklch(95% 0.035 230);  --pastel-peach: oklch(95% 0.04 55);
  --tone-lilac: oklch(48% 0.17 295); --tone-pink: oklch(50% 0.17 355); --tone-mint: oklch(46% 0.1 170);
  --tone-lemon: oklch(48% 0.1 95);   --tone-sky: oklch(48% 0.13 235);  --tone-peach: oklch(52% 0.15 45);

  --cat-violet: oklch(52% 0.19 295); --cat-violet-bg: oklch(96% 0.03 295);
  --cat-blue: oklch(52% 0.19 258);   --cat-blue-bg: oklch(96% 0.03 250);
  --cat-green: oklch(50% 0.12 160);  --cat-green-bg: oklch(96% 0.04 160);
  --cat-amber: oklch(58% 0.14 70);   --cat-amber-bg: oklch(96% 0.05 85);
  --cat-rose: oklch(54% 0.19 0);     --cat-rose-bg: oklch(96% 0.03 355);
  --cat-orange: oklch(58% 0.16 45);  --cat-orange-bg: oklch(96% 0.035 55);
  --cat-teal: oklch(52% 0.1 205);    --cat-teal-bg: oklch(96% 0.03 205);

  --color-ok: oklch(46% 0.12 150);   --color-ok-bg: oklch(94% 0.06 150);
  --color-part: oklch(50% 0.12 60);  --color-part-bg: oklch(95% 0.06 85);
  --color-visit: oklch(42% 0.03 265); --color-visit-bg: oklch(93% 0.012 265);
  --color-danger: oklch(50% 0.18 28); --color-sos-bg: oklch(95% 0.04 28);

  --marker: oklch(91% 0.17 103); --marker-2: oklch(87% 0.16 88);
  --buddy-skin: oklch(82% 0.07 272); --buddy-skin-2: oklch(74% 0.08 272); --buddy-ear: oklch(86% 0.07 350);
  --buddy-cheek: oklch(78% 0.12 8);  --buddy-eye: oklch(22% 0.04 270);   --buddy-mouth: oklch(52% 0.13 10);

  --font-display: "Anuphan", "IBM Plex Sans Thai Looped", system-ui, sans-serif;
  --font-body: "IBM Plex Sans Thai Looped", "IBM Plex Sans Thai", system-ui, sans-serif;
  --font-mono: "IBM Plex Mono", ui-monospace, monospace;
  --fs-root: 112.5%;
  --text-xs: 0.82rem; --text-sm: 0.92rem; --text-md: 1rem; --text-lg: 1.2rem; --text-xl: 1.5rem;
  --text-2xl: clamp(1.75rem, 3.6vw, 2.6rem); --text-display: clamp(2.2rem, 6vw, 4.2rem);

  --space-3xs: 0.25rem; --space-2xs: 0.5rem; --space-xs: 0.75rem; --space-sm: 1rem; --space-md: 1.5rem;
  --space-lg: 2rem; --space-xl: 3rem; --space-2xl: 5rem; --space-3xl: 7rem;
  --radius-sm: 10px; --radius-md: 18px; --radius-lg: 28px; --radius-pill: 999px;
  --tap: 44px; --measure: 38rem;
  --shadow-card: 0 1px 0 oklch(100% 0 0 / 0.8) inset, 0 18px 40px -24px oklch(30% 0.08 265 / 0.35);
  --shadow-btn: inset 0 1px 0 oklch(100% 0 0 / 0.25), inset 0 -2px 0 oklch(0% 0 0 / 0.2), 0 8px 18px -8px oklch(42% 0.2 264 / 0.6);

  --duration-stagger: 40ms; --duration-micro: 80ms; --duration-quick: 150ms; --duration-fast: 250ms;
  --duration-medium: 350ms; --duration-slow: 400ms; --duration-very-slow: 500ms;
  --ease-smooth-out: cubic-bezier(0.22, 1, 0.36, 1); --ease-out: cubic-bezier(0.23, 1, 0.32, 1); --ease-in-out: cubic-bezier(0.77, 0, 0.175, 1);
  --distance-micro: 4px; --distance-base: 8px; --distance-medium: 12px; --distance-large: 30px;
  --scale-press: 0.96; --scale-medium: 0.97; --scale-small: 0.98;
  --blur-small: 2px; --blur-medium: 3px; --blur-large: 8px;
  --dur-short: var(--duration-quick); --dur-med: var(--duration-fast); --dur-long: var(--duration-slow); /* ชื่อเดิมที่ CSS บางส่วนยังอ้าง */
}
html{ font-size: var(--fs-root); overflow-x: clip; -webkit-text-size-adjust: 100%; }
body{ margin: 0; overflow-x: clip; background: var(--color-paper); color: var(--color-ink); font-family: var(--font-body); font-size: var(--text-md); line-height: 1.7; }
h1,h2,h3,h4{ margin: 0; font-family: var(--font-display); font-weight: 700; font-style: normal; line-height: 1.3; letter-spacing: -0.01em; text-wrap: balance; overflow-wrap: anywhere; min-width: 0; }
:focus-visible{ outline: 3px solid var(--color-focus); outline-offset: 3px; }
.nw{ white-space: nowrap; }
@media (max-width: 40rem){ h1 .nw, h2 .nw{ white-space: normal; } }
```

### Tailwind v4 (`@theme`)

ทดสอบแล้วกับ Tailwind 4.3.5 ใช้ `@theme inline reference` เพื่อให้ utility อ้าง token ใน `tokens.css` ตรง ๆ โดย Tailwind ไม่สร้างตัวแปรซ้ำ (ถ้าใช้ `@theme inline` เฉย ๆ Tailwind จะสร้าง `--color-paper: var(--color-paper)` ซึ่งอ้างตัวเอง)

```css
@import "tailwindcss";
@import "./tokens.css";   /* ห้ามใส่ layer(...) เพื่อให้ค่าของระบบนี้ชนะค่าเริ่มต้นของ Tailwind */
@theme inline reference {
  --color-paper: var(--color-paper); --color-card: var(--color-card); --color-ink: var(--color-ink); --color-ink-2: var(--color-ink-2);
  --color-rule: var(--color-rule); --color-brand: var(--color-blue); --color-brand-2: var(--color-blue-2); --color-dark: var(--color-dark);
  --color-ok: var(--color-ok); --color-ok-bg: var(--color-ok-bg); --color-part: var(--color-part); --color-part-bg: var(--color-part-bg);
  --color-visit: var(--color-visit); --color-visit-bg: var(--color-visit-bg); --color-danger: var(--color-danger); --color-sos-bg: var(--color-sos-bg);
  --color-on-dark: var(--color-on-dark);
  --font-display: var(--font-display); --font-sans: var(--font-body); --font-mono: var(--font-mono);
  --radius-card: var(--radius-md); --radius-panel: var(--radius-lg);
  --ease-smooth: var(--ease-smooth-out); --ease-snappy: var(--ease-out);
}
```

ได้ utility เช่น `bg-paper` `text-ink-2` `bg-brand` `hover:bg-brand-2` `bg-ok-bg` `font-display` `rounded-card` `ease-smooth`
token บางชื่อตรงกับค่าเริ่มต้นของ Tailwind (`--ease-out`, `--ease-in-out`, `--radius-sm/md/lg`, `--text-xs` ถึง `--text-2xl`, `--font-mono`) เพราะ `tokens.css` อยู่นอก layer ค่าของระบบนี้จึงชนะ utility ของ Tailwind เช่น `rounded-md` จะได้ 18px, `text-sm` จะได้ 0.92rem และ `ease-out` จะใช้เส้นโค้งของระบบนี้

## 14. ไฟล์อ้างอิงในโปรเจกต์ ThaiOne

| ไฟล์ | มีอะไร |
|---|---|
| `mockup/index.html` | ต้นแบบที่ใช้ระบบนี้ครบทุกส่วน (CSS บล็อก v5 การ์ดและปากกาไฮไลต์, v6 มาสคอต, `<script type="module">` ริบบิ้นและมาสคอต 3D) |
| `mockup/tokens.css` | ค่า token ทั้งหมด |
| `mockup/assets/` | ภาพจริง 8 ภาพ (ต้นฉบับกับ WebP), `IMAGE_BRIEF.md`, `CREDITS.md` |
| `mockup/assets/voice/` และ `mockup/tools/elevenlabs_tts.py` | เสียงมาสคอตและสคริปต์สร้างเสียง |
| `mockup/reviews/` | ผลตรวจ UI/UX และ AI slop ที่นำมาสู่กฎในไฟล์นี้ |

---

## ภาคผนวก A — shader ริบบิ้น

```glsl
// vertex (ใส่ snoise() 3D แบบ Ashima ไว้ด้านบน)
uniform float uTime, uAmp, uTwist, uPhase, uWidth, uLen; uniform vec2 uPointer;
varying vec2 vUv; varying vec3 vN; varying vec3 vPos;
vec3 ribbon(vec2 q){
  float x = (q.x - 0.5) * uLen; float t = uTime;
  float y = sin(x * 0.42 + t * 0.32 + uPhase) * uAmp + snoise(vec3(x * 0.16, uPhase, t * 0.1)) * uAmp * 0.55;
  float z = cos(x * 0.3 + t * 0.26 + uPhase * 1.7) * uAmp * 0.9;
  float lift = exp(-pow((x - uPointer.x * uLen * 0.4) * 0.45, 2.0)) * (-uPointer.y) * 0.45;
  float ang = x * uTwist + t * 0.22 + uPhase;
  return vec3(x, y + lift, z) + vec3(0.0, cos(ang), sin(ang)) * (q.y - 0.5) * uWidth;
}
void main(){
  vUv = uv;
  vec3 p = ribbon(uv), px = ribbon(uv + vec2(0.002, 0.0)), py = ribbon(uv + vec2(0.0, 0.02));
  vN = normalize(normalMatrix * normalize(cross(px - p, py - p)));
  vec4 mv = modelViewMatrix * vec4(p, 1.0); vPos = mv.xyz; gl_Position = projectionMatrix * mv;
}
```
```glsl
// fragment
uniform float uTime, uShift, uAlpha; uniform vec3 uC1, uC2, uC3, uC4, uC5, uC6;
varying vec2 vUv; varying vec3 vN; varying vec3 vPos;
vec3 palette(float k){ float s = fract(k) * 6.0; float f = smoothstep(0.0, 1.0, fract(s));
  if (s < 1.0) return mix(uC1, uC2, f); if (s < 2.0) return mix(uC2, uC3, f); if (s < 3.0) return mix(uC3, uC4, f);
  if (s < 4.0) return mix(uC4, uC5, f); if (s < 5.0) return mix(uC5, uC6, f); return mix(uC6, uC1, f); }
void main(){
  vec3 N = normalize(vN); if (!gl_FrontFacing) N = -N;
  vec3 V = normalize(-vPos), L = normalize(vec3(0.35, 0.8, 0.55));
  float d = max(dot(N, L), 0.0);
  float spec = pow(max(dot(reflect(-L, N), V), 0.0), 28.0);
  float fres = pow(1.0 - abs(dot(N, V)), 2.4);
  vec3 col = mix(palette(vUv.x * 0.85 + vUv.y * 0.08 + uShift + uTime * 0.015), vec3(1.0), 0.1);
  col = mix(col * 0.86, col, d) + vec3(1.0) * (spec * 0.45 + fres * 0.28);
  float edge = smoothstep(0.0, 0.22, vUv.y) * smoothstep(1.0, 0.78, vUv.y);
  float ends = smoothstep(0.0, 0.14, vUv.x) * smoothstep(1.0, 0.86, vUv.x);
  gl_FragColor = vec4(min(col, vec3(1.0)), uAlpha * edge * ends);
}
```
`ShaderMaterial({ transparent: true, depthWrite: false, side: DoubleSide })`, `renderer = new WebGLRenderer({ alpha: true, powerPreference: 'low-power' })`, `setClearColor(0, 0)` สีเข้า uniform เป็น `Vector3` sRGB 0–1 (ไม่ต้องแปลงเป็น linear เพราะ shader ไม่ได้ใส่ colorspace chunk)
