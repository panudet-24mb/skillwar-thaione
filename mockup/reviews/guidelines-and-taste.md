# OneGov mockup: รีวิว Web Interface Guidelines + Design Taste (anti-AI-slop)

- ไฟล์ที่ตรวจ: `mockup/index.html` (760 บรรทัด, CSS/JS อยู่ในไฟล์เดียว)
- โหมด: ตรวจอย่างเดียว ไม่ได้แก้ไฟล์ต้นฉบับ
- skill ที่ใช้: `web-design-guidelines` (ดึงกฎล่าสุดจาก vercel-labs/web-interface-guidelines `command.md`), `design-taste-frontend` (โหมด redesign audit + Pre-Flight Check §14), `anti-ui-slop` (playbook `reference/audit.md`), `better-interface` (ใช้แค่เกณฑ์จัดลำดับความรุนแรงและ escalation triggers)
- การตรวจแบบเรนเดอร์: Chrome headless ที่ 1440×6000 (`/tmp/wdg.png`) และ 390×7000 (`/tmp/wdg-m.png`)
- ข้อจำกัด: ภาพมือถือ 390px ดูเหมือนเนื้อหาล้นขอบขวา แต่ Chrome headless มีความกว้างหน้าต่างขั้นต่ำประมาณ 500px ภาพนี้จึงอาจไม่ใช่ viewport 390 จริง ข้อนี้ถือว่า **ยังไม่ได้ยืนยัน** ต้องเช็กใน DevTools device mode อีกครั้ง ส่วน skill ย่อยของ better-interface (better-accessibility, better-layout, better-writing, better-typography, better-colors, better-ui) ไม่ได้โหลดครบทุกตัว จึงไม่ได้อ้างว่าตรวจครบทุกโดเมนตามสเปกของ skill เหล่านั้น

---

## ส่วนที่ 1: Web Interface Guidelines (รูปแบบ file:line)

### Accessibility / Focus

- `mockup/index.html:87` - `.composer textarea{outline:none}` มี specificity สูงกว่ากฎ `:focus-visible` ที่บรรทัด 27 จึงลบ focus ring ของช่องหลักของทั้งหน้า สิ่งที่มาแทนคือแค่ glow เบลอ (opacity .28→.5, บรรทัด 82-83) ซึ่งผู้สูงอายุหรือคนสายตาเลือนรางมองไม่เห็น **แก้:** ลบ `outline:none` แล้วใส่ `.composer:focus-within{border-color:var(--navy);box-shadow:0 0 0 3px #f5b400}`
- `mockup/index.html:752` (+ 749-751) - แท็บบริการหมุนเองทุก 5 วินาที หยุดเฉพาะตอน `mouseenter` ผู้ใช้มือถือ (ไม่มี hover) และผู้ใช้คีย์บอร์ดที่โฟกัสอยู่ในแท็บจะโดนเปลี่ยนเนื้อหาระหว่างอ่าน ผิด WCAG 2.2.2 (Pause, Stop, Hide) และไม่เหมาะกับผู้สูงอายุ **แก้:** เลิกหมุนอัตโนมัติ (ทางที่ถูกที่สุดคือลบ `setInterval`) หรืออย่างน้อยต้องหยุดเมื่อ `focusin`/`touchstart` และมีปุ่มหยุด
- `mockup/index.html:631-640` - placeholder แบบพิมพ์ทีละตัว (typewriter) เปลี่ยนค่า `placeholder` ทุก 18-55ms screen reader อาจอ่านค่าที่เปลี่ยนไปเรื่อย ๆ และ placeholder ถูกใช้แทนตัวอย่างคำถาม (ซึ่งมี chips ทำหน้าที่นี้อยู่แล้ว) **แก้:** ลบ typewriter ใช้ placeholder คงที่ เช่น `เช่น ใบขับขี่จะหมดเดือนหน้า ต้องทำยังไง…`
- `mockup/index.html:64` - เมนูหลักซ่อนเมื่อจอ ≤1180px และไม่มีปุ่ม hamburger ผู้ใช้แท็บเล็ตและมือถือจึงไปที่ "บริการทั้งหมด / แจ้งปัญหา / FAQ" จาก header ไม่ได้ **แก้:** เพิ่มปุ่มเมนู `<button aria-expanded aria-controls>` หรือแสดงลิงก์ 2 อันที่สำคัญที่สุดไว้ตลอด
- `mockup/index.html:35` และทุก `section[id]` - header เป็น sticky สูง 64px แต่ไม่มี `scroll-margin-top` ทำให้หัวข้อปลายทางของลิงก์ anchor (#report, #faq ฯลฯ) ถูก header บัง **แก้:** `section[id]{scroll-margin-top:80px}`
- `mockup/index.html:351, 385` - mockup หน้าจอปลอม (`.window`, `.phone`) เป็น `<div aria-label>` ที่ไม่มี role (ARIA ไม่รองรับ aria-label บน div เปล่า) และข้างในมี `<button>` จริงที่กดแล้วไม่เกิดอะไร (บรรทัด 393-394 "ยืนยันส่งเรื่อง / แก้ไข") ผู้ใช้คีย์บอร์ดจะ tab เข้าไปเจอปุ่มหลอก **แก้:** ใส่ `role="img"` + `aria-label` แล้วตั้ง `inert` ที่กล่องตัวอย่าง หรือเปลี่ยนปุ่มเป็น `<span>`
- `mockup/index.html:486` - `.more-chips` ใช้ `<span class="chip">` หน้าตาเหมือนปุ่มกดได้ แต่กดไม่ได้ ทำให้ผู้ใช้เข้าใจ affordance ผิด **แก้:** เปลี่ยนเป็น `<button class="chip" data-q="…">` ที่ส่งคำถามจริง หรือทำเป็นข้อความธรรมดาไม่มีขอบ
- `mockup/index.html:309-311` - ปุ่มไมค์ / กล้อง / ตำแหน่ง กดแล้วไม่มีผลหรือ feedback ใด ๆ ทั้งที่ "พูดแทนพิมพ์" เป็นคำสัญญาหลักสำหรับผู้สูงอายุ (บรรทัด 538, 558) **แก้:** อย่างน้อยให้แสดงข้อความ "ในต้นแบบนี้ยังไม่รองรับ" ผ่าน `aria-live`
- `mockup/index.html:300, 623` - การแตก h1 เป็น `<span>` ทีละ grapheme แล้วใส่ `aria-label` บน `<h1>` ทำให้บาง screen reader อ่านข้อความเป็นตัว ๆ หรืออ่านซ้ำ **แก้:** ลบ animation นี้ (ดูส่วนที่ 2) ถ้าจะเก็บไว้ ให้ใส่ `aria-hidden` ที่ span และวางข้อความเต็มใน `.sr-only`
- `mockup/index.html:688` - `.typing` ใช้ `aria-label` บน div ที่ไม่มี role **แก้:** ใส่ข้อความ `<span class="sr-only">กำลังตอบ…</span>`
- `mockup/index.html:304` - label ของ textarea ซ่อนโดยยืม class `.skip` ของ skip link มาใช้ร่วมกับ inline style ตอนนี้ยังใช้ได้ แต่ถ้ามีคนแก้ `.skip` ภายหลังจะพังได้ง่าย **แก้:** สร้าง `.sr-only` แยกต่างหาก

### Forms

- `mockup/index.html:305` - textarea ไม่มี `name` และฟอร์ม `autocomplete="off"` ที่บรรทัด 302 ไม่จำเป็น **แก้:** `name="question"`
- `mockup/index.html:305, 633` - `...` → `…`
- `mockup/index.html:289` - `<select>` ภาษา ไม่มี `name`, ไม่ทำงาน และไม่กำหนด `background-color/color` (Windows dark mode) **แก้:** ใช้ลิงก์ `<a hreflang="en">English</a>` แทน select จะเข้าใจง่ายกว่าสำหรับผู้สูงอายุ
- `mockup/index.html:502, 681` - checkbox เช็กลิสต์ไม่มีสถานะเก็บไว้ (รีเฟรชแล้วหาย) ในต้นแบบรับได้ แต่ควรระบุว่าเป็นตัวอย่าง

### Animation

- `mockup/index.html:139, 144` - `transition:all` → ระบุ `opacity, transform`
- `mockup/index.html:152` - progress bar animate `width` → ใช้ `transform:scaleX()` + `transform-origin:left`
- `mockup/index.html:78` - keyframe `drop` animate `filter:blur(8px)` ทีละ grapheme (ประมาณ 30 span) หนัก GPU บนมือถือราคาถูก
- `mockup/index.html:82-85` - conic glow หมุนตลอดเวลา (`animation:spin 10s infinite`) ไม่มีปุ่มหยุด ถูกปิดเฉพาะใต้ reduced-motion (บรรทัด 263) เป็น decorative loop ที่ไม่สื่อความหมายอะไร
- ✓ มี `prefers-reduced-motion` ครอบทั้งหน้า (บรรทัด 262-265) และ JS เช็ก `reduce` แล้ว

### Typography / Content

- `mockup/index.html:6` - `—` ใน `<title>` (ดูส่วนที่ 2)
- `mockup/index.html:404` - `1–2 วัน` ใช้ en-dash
- `mockup/index.html:170` - `.r-photo small` 0.68rem ≈ 12px ที่ opacity .8 เล็กเกินไปสำหรับกลุ่มผู้สูงอายุ
- `mockup/index.html:31, 42, 120, 137, 147, 148, 182, 194, 247, 255` - ข้อความเสริมจำนวนมากใช้ .75-.78rem (≈13.5-14px ที่ base 18px) อักษรไทยมีวรรณยุกต์/สระบนล่าง ขนาดนี้อ่านยากสำหรับผู้สูงอายุ **แก้:** ตั้งขั้นต่ำ .85rem (≈15px) สำหรับข้อความที่ต้องอ่านจริง
- `mockup/index.html:31` - `text-transform:uppercase` ไม่มีผลกับภาษาไทย ลบได้
- `mockup/index.html:37` - h2 ไม่มี `text-wrap:balance` หัวข้อไทยมีโอกาสตัดคำทิ้งคำเดียว (เห็นในภาพ: "ที่เหลือ OneGov ส่งให้ถูกหน่วย / งาน" ที่บรรทัด 377) **แก้:** `h1,h2{text-wrap:balance}` และครอบคำที่ห้ามตัดด้วย `white-space:nowrap` (เช่น `<span class="nw">หน่วยงาน</span>`) เพราะ browser ตัดคำไทยด้วย dictionary
- `mockup/index.html:99-100` - ตัวเลข stats ไม่มี `font-variant-numeric:tabular-nums`

### Color / Contrast (คำนวณจาก hex)

- `mockup/index.html:88` - placeholder `#8090a8` บนพื้นขาว ≈ 3.2:1 ไม่ผ่าน AA 4.5:1 **แก้:** `#5d6b82` (≈5.3:1)
- `mockup/index.html:31` - eyebrow สี teal `#0e8f86` บนขาว ≈ 4.0:1 ที่ขนาด 14px ไม่ผ่าน AA **แก้:** ใช้ teal เข้มกว่า เช่น `#0b6f68` หรือลบ eyebrow ทิ้ง (ดูส่วนที่ 2)
- `mockup/index.html:74` - gradient text blue→teal ช่วงปลาย teal บนพื้นขาว ≈ 4:1 ผ่านเฉพาะเกณฑ์ตัวใหญ่ และ forced-colors mode จะมองไม่เห็น (`color:transparent`)

### Navigation & State / Links

- `mockup/index.html:273, 504, 584, 587, 683` - `href="#"` ลิงก์ที่ไปไม่ถึงไหน (นโยบายความเป็นส่วนตัว, เงื่อนไข, Accessibility, "แจ้งว่าคำตอบไม่ถูกต้อง") สำหรับหน้าราชการ ลิงก์ legal ที่กดแล้วเด้งขึ้นบนสุดบั่นทอนความน่าเชื่อถือ **แก้:** ใช้ `aria-disabled="true"` + ข้อความ "(ยังไม่เปิดในต้นแบบ)"
- `mockup/index.html:419-424, 733-746` - แท็บไม่ sync กับ URL และไม่รองรับปุ่ม Home/End

### Dark mode / Theming / Performance

- `<head>` (บรรทัด 3-11) - ไม่มี `<meta name="theme-color">`, ไม่มี `color-scheme`, ไม่มีโหมดมืด
- `mockup/index.html:11` - ดึง Google Fonts ผ่าน `<link>` มี preconnect แล้ว ✓ แต่ production ควร self-host (data residency ของหน่วยงานรัฐ)
- `mockup/index.html:28` - ✓ มี skip link

### Touch

- ไม่มี `touch-action:manipulation` และ `-webkit-tap-highlight-color` บนปุ่ม/ชิป
- `mockup/index.html:290` - ปุ่ม CTA ใน nav กำหนด padding inline `.5rem 1rem` ทำให้สูงประมาณ 40px ปุ่ม `ก ก ก` ของ fs-group (บรรทัด 285-287, padding `.25rem .6rem`) สูงประมาณ 32px ต่ำกว่า 44px ที่ควรเป็นสำหรับผู้สูงอายุ

---

## ส่วนที่ 2: Design Taste (design-taste-frontend + anti-ui-slop)

### Design Read

**"อ่านงานนี้ว่า:** landing page บริการภาครัฐสำหรับประชาชนไทยทุกวัยรวมถึงผู้สูงอายุ ภาษาภาพควรเป็นแบบ trust-first ทางการแต่เป็นมิตร โน้มไปทาง GOV.UK / USWDS / DGA Thailand design system มากกว่า SaaS AI landing"

**Dial ที่ควรเป็น (preset Public-sector service):** `DESIGN_VARIANCE 3 / MOTION_INTENSITY 2 / VISUAL_DENSITY 5`
**Dial ที่หน้านี้เป็นจริง:** ประมาณ `5 / 7 / 5` คือ motion สูงเกินบรีฟไปมาก (ชื่อหัวเรื่องหล่นทีละตัว, glow หมุน, typewriter, demo เล่นเอง, แท็บหมุนเอง, reveal ทุก section)

### Verdict: **ยังไม่ผ่าน Pre-Flight**

เนื้อหาดีกว่าค่าเฉลี่ยของงาน AI มาก: copy จริงจัง อ้างหน่วยงานจริง (ThaID, DLT Smart Queue, Traffy Fondue, 1111, 1567) มีป้าย "ออนไลน์ได้ครบ / บางส่วน / ต้องไปสำนักงาน" มีแถบ "ต้นแบบแนวคิด" ระบุแหล่งที่มาของตัวเลข 4,429/145 และมีปุ่มปรับขนาดตัวอักษร ส่วนนี้ควรเก็บไว้ทั้งหมด

แต่ **เปลือกภาพ** ใช้สูตร "AI SaaS landing 2024-25" เกือบครบ: hero กึ่งกลางที่หัวข้อเป็น gradient text, กล่องแชทที่มี glow conic เบลอหมุน, ชิปอีโมจิ, แถบ stats, eyebrow สี teal เหนือทุก section, หน้าต่างเบราว์เซอร์ปลอมที่มีจุดแดงเหลืองเขียว, กรอบมือถือปลอม, การ์ดเท่ากัน 3 ใบ, กริด 3×2 ไอคอนอีโมจิ, ตารางเปรียบเทียบที่ไฮไลต์คอลัมน์ "us", และกล่อง CTA gradient navy→teal ปิดท้าย คนที่เห็นเว็บ AI มาเยอะจะจำได้ภายใน 2 วินาที ซึ่งตรงกับสิ่งที่ผู้ใช้กังวล

### Findings (เรียงตามผลต่อความรู้สึก "AI-generated" และผู้ใช้จริง)

| # | ระดับ | สิ่งที่เจอ | ตำแหน่ง | วิธีแก้ |
|---|---|---|---|---|
| T1 | HIGH | **Hero ใช้สูตร AI**: กึ่งกลาง + gradient text + glow conic หมุน + ชื่อหัวเรื่องหล่นทีละตัวแบบเบลอ | 70-85, 300, 606-624 | เอา gradient text ออก (h1 เป็นสี navy ทึบ), ลบ conic glow + `@property --a`, ลบ drop animation ใช้กรอบกล่องถามแบบทึบ 2px navy เปลี่ยน hero เป็นแบบชิดซ้าย: หัวข้อ + กล่องถามฝั่งซ้าย ฝั่งขวาเป็นรายการ "เรื่องที่คนถามบ่อยสัปดาห์นี้" หรือรูปถ่ายจริงของเคาน์เตอร์บริการ/ประชาชน |
| T2 | HIGH | **Eyebrow ทุก section**: 8 อันใน 10 section (กฎ: ไม่เกิน ceil(10/3)=4) และเป็น teal ตัวเล็กที่ contrast ไม่ผ่าน | 299, 341, 375, 415, 495, 512, 531, 547 | เก็บไว้แค่ hero หรือไม่เก็บเลย หัวข้อ h2 ภาษาไทยชัดอยู่แล้ว |
| T3 | HIGH | **Div-based fake screenshots**: หน้าต่างเบราว์เซอร์ปลอม (จุดแดงเหลืองเขียว + URL `onegov.example/ask`) และกรอบมือถือปลอมพร้อม notch | 132-170, 351-372, 385-407 | ลบกรอบ chrome ปลอม ให้ demo เป็น "ชิ้น UI จริงของคำตอบ" วางบนพื้นเรียบ (ใช้ `.ai-card` เดิมได้เลย) หรือใช้ภาพหน้าจอจริงหลังทำต้นแบบเสร็จ ลบ progress bar ที่มี track (151-152) ด้วย ซึ่งเป็น dashboard clutter |
| T4 | HIGH | **Motion เกินบรีฟภาครัฐ**: แท็บหมุนเอง, typewriter, demo เล่นเอง, reveal ทุกกล่อง, typing dots | 77-85, 139-145, 258-260, 631-640, 699-731, 748-752 | ตั้ง MOTION 2: เหลือเฉพาะ feedback (hover/active/focus) และ demo ที่ผู้ใช้กด "เล่น" เอง ลบ `.reveal` ออกจากทุก section เพราะเนื้อหาราชการไม่ควรต้องรอให้โผล่ |
| T5 | HIGH | **Layout ซ้ำแบบ template**: การ์ดเท่ากัน 3 ใบ "ขั้นที่ 1/2/3" (ป้าย generic step label ที่ skill ห้าม) + กริด 3×2 การ์ดไอคอนอีโมจิ + split ซ้าย-ขวา 3 section ติดกัน (story, report, services panel) | 205-211, 226-232, 498-505, 533-540 | "ใช้งานยังไง" เปลี่ยนเป็นเส้นลำดับแนวตั้งที่ป้ายคือคำกริยา ("ถาม" "ตรวจเอกสาร" "ยื่นเอง") ส่วน "ความปลอดภัย" เปลี่ยนเป็นรายการ 2 คอลัมน์แบบไม่มีการ์ด ใช้ `border-top` คั่นกลุ่ม เอาข้อ "ไม่ขอรหัสผ่าน" ขึ้นเป็นข้อความเด่นข้อเดียว |
| T6 | MEDIUM | **อีโมจิเป็นไอคอนทั้งหน้า** (ชิป, แท็บ, feature list, trust, demo task, avatar 👨🏻‍🔧) แสดงต่างกันตามเครื่อง และ Windows/Android รุ่นเก่าแสดงเป็นกล่อง | 309-323, 343, 360-366, 380-383, 419-424, 534-539 | ใช้ไอคอนชุดเดียว (Phosphor หรือ Tabler, stroke 1.5) และลบอีโมจิออกจากชิปโดยไม่ต้องใส่อะไรแทน ข้อความไทยพอแล้ว |
| T7 | MEDIUM | **Pastel gradient คนละสีทุกกล่อง** p1-p6, c1-c3 รวมถึงม่วงอ่อน `#f4f0ff` (LILA tell) ทำให้ไม่มีสีหลักที่ล็อกไว้ | 191-193, 211, 102 (story bg), 240 (final) | ล็อกพาเลต: navy เป็นสีหลัก, พื้นขาว/เทาเย็น `#f6f8fb` อันเดียว, เขียว/อำพัน/แดงใช้เฉพาะป้ายสถานะ ลบ gradient ทั้งหมด |
| T8 | MEDIUM | **Hero stack เกิน 4 ชิ้น**: eyebrow + h1 + กล่องถาม + ชิป 6 อัน + sub + stats 3 ช่อง และ sub (คำอธิบายคุณค่า) วางอยู่ *ใต้* ชิป ผิดลำดับการอ่าน | 299-334 | ย้าย sub ไปไว้ใต้ h1 ทันที (ไม่เกิน 20 คำ) แล้วย้าย stats ออกไปเป็นแถบใต้ hero หรือตัด "1 ที่" (บรรทัด 332) ที่ไม่ใช่ข้อมูล |
| T9 | MEDIUM | **Em/en-dash และ middle-dot ล้น**: `—` ใน title, `–` ใน timeline, `·` ใช้เป็นตัวคั่นทั่วไปมากกว่า 10 จุด | 6, 404, 356, 360-366, 400, 683, 590 | `—` → `:` หรือ `|`, `1–2` → `1-2`, `·` เหลือไม่เกิน 1 ตัวต่อบรรทัด ส่วนที่เกินให้ขึ้นบรรทัดใหม่ |
| T10 | MEDIUM | **สถานะระบบปลอม "● ปกติ"** ใน CTA ปิดท้าย (decorative status dot + ข้อมูลที่ไม่มีจริง) | 570-575 | ลบ status-box หรือเหลือเฉพาะ "ฟรี" และ "ติดต่อเจ้าหน้าที่ 1111" แบบข้อความธรรมดา |
| T11 | MEDIUM | **ตารางเปรียบเทียบแบบ "us vs them"** ไฮไลต์คอลัมน์ตัวเอง โทนขายของแบบ SaaS ซึ่งไม่เข้ากับบริการรัฐที่ต้องทำงานร่วมกับช่องทางเดิม | 510-524 | เปลี่ยนเป็น "OneGov ทำอะไร / ไม่ทำอะไร" สองคอลัมน์ (ซึ่งตรงกับจุดขายเรื่องความน่าไว้ใจ) |
| T12 | LOW | **Persona "คุณสมชาย, 48 ปี"** เป็นชื่อสามัญที่สุดแบบ "John Doe" ของไทย + avatar อีโมจิ | 343-346 | ใช้ชื่อ/บริบทเฉพาะขึ้น เช่น "ป้าวรรณา, 67 ปี, แม่ค้าตลาดบางใหญ่" และควรเป็นผู้สูงอายุจริงให้ตรงกลุ่มเป้าหมาย หรือใช้รูปถ่ายจริง (ได้รับอนุญาต) |
| T13 | LOW | **โลโก้ "1G" gradient ในกล่องโค้ง** เป็น monogram ทั่วไป | 55, 273 | ใช้ wordmark ตัวหนาสี navy ไม่มี gradient หรือทำเครื่องหมายที่สื่อ "ช่องทางเดียว" แบบเรขาคณิตง่าย ๆ |
| T14 | LOW | **ไม่มีภาพจริงเลย** มีแค่ div mockup + อีโมจิ (กฎ 4.8) | ทั้งหน้า | ใส่ภาพถ่ายจริงอย่างน้อย 2 จุด (คนจริงที่สำนักงานเขต/ผู้สูงอายุใช้มือถือ) ใส่ `width/height` และ `loading="lazy"` |
| T15 | LOW | **Shape lock ไม่นิ่ง**: radius 6/10/12/14/16/18/20/22/26/28/38/999 | 26, 55, 86, 133, 207, 228, 240 | กำหนดสเกล: ปุ่ม/ชิป = pill, การ์ด/กล่อง = 12px, input = 8px |
| T16 | LOW | **ไม่มีโหมดมืด** (skill กำหนดสำหรับหน้าผู้บริโภค) | `:root` 13-24 | ภาครัฐยอมรับการมีโหมดสว่างอย่างเดียวได้ แต่ควรระบุเป็นการตัดสินใจ และใส่ `color-scheme:light` |

### Pre-Flight Check สรุป (เฉพาะข้อที่เกี่ยว)

| ข้อ | ผล |
|---|---|
| Zero em-dash | ❌ (บรรทัด 6, 404) |
| Page theme lock | ✓ สว่างทั้งหน้า (CTA ท้ายเป็นบล็อกเข้ม แต่เป็นกล่อง ไม่ใช่ทั้ง section) |
| Color consistency lock | ❌ gradient pastel 9 แบบ + ม่วง |
| Shape consistency lock | ❌ |
| Button contrast | ✓ |
| Form contrast | ❌ placeholder 3.2:1 |
| Hero fits viewport / stack ≤ 4 | ❌ 6 ชิ้น, stats อยู่ใน hero |
| Eyebrow count ≤ 4 | ❌ 8 |
| No 3 equal cards | ❌ (498) |
| No div fake screenshots | ❌ (351, 385) |
| No generic step labels | ❌ "ขั้นที่ 1/2/3" |
| No decorative dots / fake status | ❌ (571) |
| Progress bar with track | ❌ (151) |
| Motion motivated + เหมาะกับ dial | ❌ |
| Reduced motion | ✓ |
| Real images | ❌ |
| Icons from one library | ❌ อีโมจิ |
| Nav single line ≤ 80px | ✓ ที่ 1440 แต่ ≤1180 ไม่มีเมนู |
| No duplicate CTA intent | ✓ ("ถาม OneGov" ใช้ label เดียวกันทั้งหน้า) |
| Copy self-audit | ✓ ส่วนใหญ่ดี มีหัวข้อตัดคำผิดที่ "หน่วย/งาน" (377) |
| Fake-precise numbers | ✓ มีแหล่งอ้างอิงที่บรรทัด 590 |

### ทิศทางที่แนะนำ (ไม่ต้องรื้อเนื้อหา)

เข้าสู่ **Redesign - Overhaul ระดับภาพ แต่เก็บเนื้อหาและ IA ไว้ทั้งหมด** ตามลำดับ lever ของ skill:

1. **ลบก่อน:** gradient text, conic glow, drop/typewriter, `.reveal`, กรอบเบราว์เซอร์/มือถือปลอม, eyebrow 7 อัน, status-box, อีโมจิ, gradient พื้นหลังทั้งหมด การลบอย่างเดียวจะลดความรู้สึก "AI-made" ได้มากที่สุดต่อแรงที่ใช้
2. **ใช้ระบบที่มีอยู่จริง:** อ้างอิง DGA Thailand Government Website Standard / GOV.UK pattern สำหรับ header, ช่องค้นหา, ป้ายสถานะ, accordion (FAQ ตอนนี้ดีอยู่แล้ว)
3. **พาเลต:** navy `#0f2c5c` + ขาว + เทาเย็น 1 ระดับ ใช้สีสถานะเฉพาะป้าย ไม่ใช้ teal เป็นสีตกแต่ง
4. **จุดเด่นเฉพาะตัว (signature):** ใช้ป้าย "ออนไลน์ได้ครบ / บางส่วน / ต้องไปสำนักงาน" เป็นภาษาภาพหลักของทั้งเว็บ (เช่น ใช้ในทุกคำตอบ ทุกบริการ และใน hero) ซึ่งเป็นสิ่งที่เว็บ AI ทั่วไปไม่มี และตอบโจทย์ประชาชนจริง
5. **สำหรับผู้สูงอายุ:** ข้อความขั้นต่ำ 15px, ปุ่มสูง ≥ 44px, ไม่มีอะไรเคลื่อนเอง, ปุ่มไมค์ต้องทำงานหรือบอกชัดว่ายังไม่ทำงาน
