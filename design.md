# ถอดรหัส Landing Page ของ woowey.ai → Playbook สำหรับขาย 2day

> ศึกษาจาก https://woowey.ai (หน้าแรก, เปิดดูจริงที่ความกว้าง 1440px, 26 ต.ค. 2569)
> เอกสารนี้แยกเป็น 4 ส่วน: **(A) เขาขายยังไง** · **(B) เขาทำ animation ยังไง (พร้อมวิธีทำเอง)** · **(C) แปลงมาใช้กับ 2day ในฐานะ AI ERP** · **(D) โชว์ AI use case และคลิปจากมือถือ**
>
> **v2 (26 ต.ค. 2569):** อัปเดตส่วน C ให้ 2day เป็น AI ERP ครบทุกแผนก (HR · จัดซื้อจัดจ้าง · ขาย/ใบเสนอราคา · บัญชี · โปรเจกต์) และเพิ่มส่วน D ทั้งหมด
>
> ⚠️ ลอก "วิธีคิด โครงสร้าง และเทคนิค" ได้เต็มที่ แต่ห้ามเอารูป โลโก้ ข้อความ หรือโค้ดของเขามาใช้ตรง ๆ ทุกอย่างในส่วน C เป็นข้อความและโค้ดที่เขียนใหม่สำหรับ 2day

---

## สารบัญ

- [TL;DR — 10 อย่างที่ทำให้หน้านี้ขายได้](#tldr)
- **A. กลยุทธ์การขายและการสื่อสาร**
  - [A1. ภาพรวมและเทคโนโลยีที่ใช้](#a1)
  - [A2. โครงเรื่องทั้งหน้า (Sales Narrative)](#a2)
  - [A3. เจาะทีละ Section](#a3)
  - [A4. เทคนิคการเขียน Copy](#a4)
  - [A5. Design System](#a5)
- **B. Animation Catalog (ทำเองได้ทุกตัว)**
  - [B0. ฐานรากที่ต้องตั้งก่อน](#b0)
  - [B1–B20 รายตัว](#b1)
- **C. แปลงมาใช้กับ 2day (AI ERP)**
  - [C1. ความต่างที่ต้องรู้ก่อนลอก](#c1)
  - [C2. โครงหน้า 2day แบบ section ต่อ section (พร้อมร่าง copy)](#c2)
  - [C3. ลำดับการลงมือทำ](#c3)
  - [C4. Checklist ก่อนขึ้นจริง](#c4)
- **D. โชว์ AI Use Case ให้เห็นว่า "ง่าย" + คลิปจากมือถือ**
  - [D1. หลักการโชว์ความง่าย](#d1)
  - [D2. คลัง Use Case 16 ตัว](#d2)
  - [D3. Animation Patterns สำหรับโชว์ AI (P1–P10)](#d3)
  - [D4. วิธีทำคลิปจากมือถือ](#d4)
  - [D5. วางของในหน้าไว้ตรงไหน](#d5)
  - [D6. วัดผล](#d6)

---

<a id="tldr"></a>
## TL;DR — 10 อย่างที่ทำให้หน้านี้ขายได้

1. **Hero คือช่องพิมพ์ ไม่ใช่สโลแกน** — หัวเรื่องคือ "อยากได้อะไร? บอกเรา" แล้วข้างล่างคือกล่องแชทใหญ่ ผู้เข้าชมเริ่ม "ใช้สินค้า" ได้ตั้งแต่วินาทีแรก (product-led hero)
2. **เล่าเรื่องผ่านลูกค้า 1 คนตลอดทั้งหน้า** — ร้านนวดในกระบี่ 3 สาขา + ลูกค้าชื่อ Emma ปรากฏซ้ำใน demo, ใน AI chat, ในตัวอย่างหลังบ้าน คนดูจำได้และรู้สึกว่าเป็นเรื่องจริง
3. **Show, don't tell** — แทบไม่มีภาพประกอบลอย ๆ ทุก visual คือ "UI ของจริงย่อส่วน" ที่ขยับเองได้
4. **ประโยคเดียว → ระบบครบ** — demo หลักแสดงให้เห็นว่าเล่าความต้องการประโยคเดียว ระบบแตกเป็นงานย่อย แล้วทำเสร็จทีละงาน (คีย์เวิร์ดในประโยคถูกไฮไลต์ตามงานที่กำลังทำ)
5. **ตัวเลขชัดทุกจุด** — 1 นาที, 1–7 วัน, ฿833, 300–5,000 เครดิต, ตอบใน 4 ชม.–3 วัน ไม่มีคำลอย ๆ อย่าง "รวดเร็ว" "คุ้มค่า"
6. **ปิดข้อโต้แย้งเป็นระบบ** — section เปรียบเทียบ + "เราทำให้ แต่คุณยังคุมได้" + FAQ 14 ข้อ ตอบเรื่องเงิน เวลา ความเป็นเจ้าของข้อมูล การย้ายระบบ สัญญา
7. **"เริ่มเล็ก แล้วโตต่อ"** — ลดความกลัวการลงทุนก้อนใหญ่ บอกชัดว่าเพิ่มทีหลังได้โดยข้อมูลเดิมยังอยู่
8. **ราคา: anchor + โชว์รายปีก่อน** — ค่าเริ่มต้นคือรายปี (฿833) ขีดฆ่าราคารายเดือน (฿999) + ป้าย "จ่าย 10 ได้ 12" + แพ็กเกจกลางมีกรอบรุ้ง "นิยมสุด"
9. **ภาษาพูดแบบเจ้าของร้าน** — ไม่มีศัพท์เทคนิค ไม่มีคำว่า platform/solution ทุกประโยคอ่านแล้วเหมือนคนคุยกัน
10. **Motion มีหน้าที่** — animation ทุกตัว "อธิบายสินค้า" (ทำงานยังไง เร็วแค่ไหน ต่อยอดยังไง) ไม่ใช่แค่ความสวย และเคารพ `prefers-reduced-motion`

---

# A. กลยุทธ์การขายและการสื่อสาร

<a id="a1"></a>
## A1. ภาพรวมและเทคโนโลยีที่ใช้

| หัวข้อ | สิ่งที่พบ |
|---|---|
| Framework | Next.js (Turbopack build) + Tailwind CSS v4 (มี class แบบ `[--reveal-delay:0.3s]`) |
| Smooth scroll | **Lenis 1.3.x** |
| Animation library | **Motion** (Framer Motion รุ่นใหม่) สำหรับ state/scroll ที่ซับซ้อน + CSS keyframes สำหรับของง่าย |
| 3D | **Three.js r184** — กำแพงรูปโค้งใน hero และริบบิ้นรูปคลื่นใน CTA ท้ายหน้า |
| WebGL ล้วน | canvas WebGL2 แยกสำหรับท้องฟ้า/เมฆใน section demo |
| Canvas 2D | ลายจุด (dot grid) พื้นหลัง hero และ CTA ท้าย |
| CSS ขั้นสูง | `@property` (หมุน conic-gradient), `animation-timeline: view()` (scroll-driven), `linear()` easing แบบสปริง |
| ฟอนต์ | หัวเรื่อง: **Poppins** (semibold 600) · เนื้อหา: **Geist** · ภาษาไทย fallback: **IBM Plex Sans Thai** |
| สี | พื้นขาว `#fff`, ตัวอักษร `#0a0a0a`, เทารอง `#525252`, เส้น `#e5e5e5`, accent = ดำ, ไฮไลต์ = ไล่สีรุ้ง 6 สี |
| ความยาวหน้า | ~16,000px ที่จอ 1440px · 12 section |
| Accessibility | มีลิงก์ "ข้ามไปยังเนื้อหาหลัก", ปิด animation เมื่อผู้ใช้ตั้ง reduced motion |
| Analytics | GA4 + GTM + Cloudflare Insights |

<a id="a2"></a>
## A2. โครงเรื่องทั้งหน้า (Sales Narrative)

หน้านี้ไม่ได้เรียงตาม "ฟีเจอร์" แต่เรียงตาม **คำถามที่อยู่ในหัวลูกค้าตามลำดับเวลา**

| # | Section (id) | คำถามในหัวลูกค้า | หน้าที่ทางการขาย | Visual หลัก |
|---|---|---|---|---|
| 1 | Hero (`#hero`) | "ที่นี่ทำอะไร? ฉันต้องทำอะไร?" | Hook + ให้ลองใช้ทันที | กล่องแชทเรืองแสงรุ้ง + กำแพงรูปธุรกิจโค้ง 3D |
| 2 | Story demo (สูง 320svh) | "จริงเหรอ? มันทำงานยังไง?" | พิสูจน์ด้วยการแสดงให้ดู | ซูมเข้าหน้าจอแอป → พิมพ์โจทย์ → แตกงาน → ทำเสร็จทีละงาน |
| 3 | `#business` | "แล้วธุรกิจแบบฉันล่ะ?" | ขยายกลุ่มเป้าหมาย / ให้คนดูเห็นตัวเอง | Tabs 5 ประเภท + mock UI ของแต่ละแบบ + chip ธุรกิจอื่น |
| 4 | `#capabilities` | "เริ่มยังไง ยุ่งยากไหม?" | ลดแรงเสียดทาน (3 ขั้นตอน) | 3 การ์ด mini-UI: เล่า → ดู/แก้ → อนุมัติ |
| 5 | `#assistant` | "มีอะไรเกินกว่าเว็บธรรมดาไหม?" | ตัวสร้างความต่าง (AI) | แชท AI เล่นวนเอง มีปุ่มอนุมัติ |
| 6 | `#services` | "ทำอะไรได้บ้าง ครบไหม?" | ความครบ (breadth) | พื้นกระเบื้องเอียง 3D 32 ชิ้น |
| 7 | `#plans` | "ถ้าวันหน้าอยากได้เพิ่ม ต้องเริ่มใหม่ไหม?" | ลดความกลัว lock-in | Stepper เพิ่มทีละโมดูล |
| 8 | `#compare` | "ต่างจากทางเลือกอื่นยังไง?" | วางตำแหน่งเทียบคู่แข่ง | ตาราง 3 ทาง + race bar |
| 9 | `#pricing` | "เท่าไหร่?" | ปิดการขาย | 4 แพ็กเกจ, toggle รายเดือน/รายปี |
| 10 | `#faq` | "แล้วถ้า...?" | ปิดข้อโต้แย้งที่เหลือ | Accordion |
| 11 | `#blog` | "ไว้ใจได้ไหม รู้จริงไหม?" | Authority + SEO | การ์ดบทความ |
| 12 | Final CTA + Footer | "โอเค เริ่มยังไง?" | เรียกให้ลงมือ + ช่องทางติดต่อ | ริบบิ้นรูปคลื่น 3D + ตาราง "สถานะ" |

**สังเกต:** ราคาโผล่ "ก่อน" section ราคาอยู่แล้ว 2 ครั้ง (ใต้ขั้นตอน 3 ขั้น และใน meta description) — ลูกค้าไม่ต้องกลัวว่าจะแพงจนไม่กล้าเลื่อนต่อ

<a id="a3"></a>
## A3. เจาะทีละ Section

### 1) Navigation
- **ซ้าย**: แคปซูลสีดำลอย (floating pill) รวมโลโก้ + เมนู 4 อัน (บริการ ▾, สำหรับธุรกิจ ▾, ราคา, บทความ) — เมนูน้อย ไม่ล่อให้ออกจากหน้า
- **ขวา**: ภาษา, ปุ่มเข้าสู่ระบบ (เทาอ่อน), ปุ่ม CTA หลัก "บอกเรา" สีดำ **ขอบรุ้งหมุน** — CTA เด่นที่สุดในหน้าจอเสมอ
- เมื่อเลื่อนลง โลโก้เต็มหดเหลือแค่ไอคอน (ประหยัดพื้นที่ + รู้สึก "app-like")
- dropdown "สำหรับธุรกิจ" พาไปหน้าย่อยรายอุตสาหกรรม (คลินิก, สปา, ร้านอาหาร ฯลฯ) = landing page เฉพาะกลุ่ม + SEO

### 2) Hero
- **Headline**: คำถาม + คำสั่งสั้น ๆ (ตัวใหญ่ 72px, semibold, ตัวอักษรชิดกัน -0.02em) แต่ละตัวอักษรตกลงมาพร้อม blur → ชัด
- **กล่องแชท (composer)**: ใหญ่ เรืองแสงรุ้งรอบ ๆ, placeholder พิมพ์ตัวอย่างโจทย์ธุรกิจหมุนเวียนไปเรื่อย ๆ (ร้านอาหาร, บริษัทรับทำงาน, อู่ซ่อมรถ...) → คนดูได้ไอเดียว่าจะพิมพ์อะไร และเห็นว่ารองรับหลายธุรกิจ
- **Sub-headline**: อยู่ "ใต้" กล่อง ไม่ใช่เหนือ — บอกว่าคือบริการอะไร + โมเดลรายเดือน
- **ฐานล่าง**: กำแพงรูปถ่ายธุรกิจจริง (ร้านอาหาร สปา ช่าง ฯลฯ) เรียงโค้งเป็นวงแบบเรามองจากในกระบอก เลื่อนไหลตลอด = "ธุรกิจหลากหลายใช้ได้" โดยไม่ต้องพูด
- **ลายจุดจาง ๆ** ด้านหลัง ให้ความรู้สึก "เทคโนโลยี" แต่ไม่รก

### 3) Story Demo (หัวใจของหน้า)
เป็น section สูง 320svh ที่ "ปักหมุด" (sticky) แล้วเล่าเรื่องตามการเลื่อน + เล่นอัตโนมัติ:

1. **ประโยคโจทย์** ของเจ้าของร้านนวดขึ้นกลางจอ สีเทา → **คำค่อย ๆ เข้มขึ้นตามการเลื่อน** (อ่านไปพร้อมกับเลื่อน)
2. หน้าต่างแอปเล็ก ๆ (พื้นหลังท้องฟ้า + เมฆ) โผล่ขึ้น แล้ว **ขยายจนเต็มจอ** เหมือนกล้องซูมเข้าไปในจอคอมพ์
3. หัวเรื่องใหม่โผล่: ใจความ "เล่าแค่นี้พอ ที่เหลือเราทำ"
4. ในกล่องแชทของแอป **ประโยคโจทย์ถูกพิมพ์ทีละตัว** → กดส่ง → กลายเป็นบับเบิลข้อความ
5. **คีย์เวิร์ดในประโยคถูกไฮไลต์สีน้ำเงิน** (หลายสาขา, เว็บจองคิว, จ่ายเงิน, ขายน้ำมันนวดออนไลน์) + ข้อความสถานะ "รับเรื่องแล้ว · แตกเป็น 3 งาน"
6. การ์ดงาน 3 ใบเรียงแนวนอน แต่ละใบมีสถานะ **รอคิว → กำลังทำ x% → เสร็จแล้ว** พร้อม progress bar
7. ระหว่าง "กำลังทำ" มี **หน้าต่างแอปจำลองเด้งขึ้นมา** แล้ว **คลิกเองอัตโนมัติ**: เลือกสาขา → เลือกหมอนวด → เลือกเวลา → กดจ่ายมัดจำ → "รับมัดจำแล้ว · ยืนยันทาง LINE"
8. หน้าต่างหดกลับเป็นรูป thumbnail ในการ์ด สถานะเป็น ✓ เสร็จแล้ว → การ์ดเลื่อนไปงานถัดไป (ร้านค้าออนไลน์: กดหยิบสินค้า, ออเดอร์ #1024 รอจ่าย → จ่ายแล้ว → กำลังจัดส่ง) → งานที่ 3 (หลังบ้าน: ตารางหมอนวด 9 คน, inbox รวม LINE + WhatsApp, ประวัติลูกค้า Emma มาแล้ว 3 ครั้ง)

**ทำไมได้ผล:** คนดูไม่ต้องจินตนาการเลย เห็นทั้ง input (ประโยคเดียว), process (แตกงาน, กำลังทำ), output (ระบบที่ลูกค้าใช้ได้จริง) และ "ผลลัพธ์ทางธุรกิจ" (มัดจำเข้า, ออเดอร์เข้า, ทีมได้ตาราง) ภายใน 30–40 วินาที

### 4) ธุรกิจไหนก็ใช้ได้ (`#business`)
- Segmented tabs 5 แบบ: นัดหมาย / คอร์สออนไลน์ / เว็บบริษัท / ร้านค้าออนไลน์ / ระบบเฉพาะธุรกิจ — **เปลี่ยนเองอัตโนมัติ** และกดเองได้
- แต่ละ tab = การ์ดใหญ่พื้นไล่สีพาสเทล แบ่ง 2 ฝั่ง:
  - ซ้าย: ป้ายเล็ก "เจ้าของบอกว่า" → **คำพูดลูกค้าในเครื่องหมายคำพูด** (ตัวใหญ่) → "ที่ได้ไป" 3 bullet มีเครื่องหมายถูก
  - ขวา: mock UI ของระบบนั้น (เช่น ฟอร์มขอใบเสนอราคา, บอร์ดสถานะรถในอู่)
- ใต้การ์ด: chip ธุรกิจอื่น ๆ 10 แบบ + chip สุดท้าย "ไม่อยู่ในนี้ก็บอกได้" (สีน้ำเงิน = ลิงก์)

**Pattern ที่ควรลอก:** `คำพูดลูกค้า (ปัญหา) → สิ่งที่ได้ (3 ข้อ) → ภาพของจริง`

### 5) 3 ขั้นตอน (`#capabilities`)
- หัวเรื่องเป็น promise ที่วัดได้ (เห็นของจริงภายใน 1 นาที) + ย่อหน้าตั้ง expectation ตรงไปตรงมา (เห็นตัวอย่างเร็ว แต่งานเต็มใช้ 1–7 วัน / 2–4 สัปดาห์)
- 3 การ์ด พื้นไล่สี (ม่วงอ่อน → ชมพูอ่อน → เขียวมิ้นต์) แต่ละการ์ดมี mini-UI:
  1. **บอก** — แชทสั้น ๆ ถาม-ตอบ 1 คำถาม (แสดงว่าไม่ต้องกรอกฟอร์มยาว)
  2. **ดูของจริงแล้วบอกว่าปรับตรงไหน** — preview เว็บ + คอมเมนต์ "ขอรูปสว่างกว่านี้" + "แก้แล้ว รอคุณดู"
  3. **อนุมัติแล้วเปิดใช้** — checklist + ปุ่ม "คุณอนุมัติแล้ว" + สถานะเปิดใช้บนโดเมนร้าน
- ปิดท้ายด้วยราคาเริ่มต้น + ลิงก์ "ดูราคา" (micro-CTA)

### 6) ผู้ช่วย AI (`#assistant`)
- ซ้าย: หัวเรื่อง 3 บรรทัด + อธิบายว่า AI "ลงมือทำ ไม่ใช่แค่ตอบ" + grid 6 ความสามารถ (ไอคอน + หัวข้อ + 1 บรรทัด)
- ขวา: หน้าต่างแชท AI ที่ **เล่นวนเอง**:
  - ถามจำนวนคิววันนี้ → AI ตอบตัวเลขแยกสาขา
  - สั่งเลื่อนคิว Emma → AI **เสนอการ์ดให้กดอนุมัติ** (ปุ่มอนุมัติ / ไม่ใช่) → เลื่อนแล้ว + แจ้งลูกค้าทาง LINE แล้ว
  - ถามว่าลีดไหนน่าตาม → AI ชี้ 2 ราย พร้อมเหตุผล + สร้างงานติดตาม
- จุดขายแฝง: **human-in-the-loop** (AI เสนอ คนกดอนุมัติ) = ลดความกลัว AI ทำพลาด
- บรรทัดเล็กใต้สุดบอกเรื่องเครดิต AI ต่อเดือน (โปร่งใสเรื่องค่าใช้จ่าย)

### 7) ขอได้ทุกอย่าง (`#services`)
- 32 ความสามารถ แสดงเป็น "กระเบื้อง" สีพาสเทลวางบนพื้นเอียงแบบมุมมอง 3D (perspective) — ชิ้นท้ายสุดเป็นเส้นประ "อะไรก็บอกได้"
- ให้ความรู้สึก "เยอะมาก ครบมาก" โดยไม่ต้องอ่านทีละอัน (breadth at a glance)

### 8) เริ่มอย่างเดียว แล้วค่อยเพิ่ม (`#plans`)
- ซ้าย: หัวเรื่อง + ย่อหน้าเล่าเส้นเวลา (วันนี้แค่เว็บ → พรุ่งนี้รับจอง → ปีหน้าเปิดสาขา) + stepper 5 ขั้น
- ขวา: การ์ด "แอปของร้าน" ที่ **เพิ่มแถวโมดูลทีละอันอัตโนมัติ** พร้อมป้าย "เพิ่มใหม่", avatar ทีมเพิ่มขึ้น, ด้านล่างยืนยัน "ลูกค้า 1,284 คน · ข้อมูลชุดเดิม"
- ข้อความแฝง: **ไม่ต้องย้ายระบบ ไม่ต้องเริ่มใหม่** = ตอบความกังวล lock-in และต้นทุนในอนาคต

### 9) เปรียบเทียบ (`#compare`)
- หัวเรื่อง: ไม่ได้บอกว่า "ดีกว่า" แต่บอกว่า "วิธีทำงานต่างกัน" (ฉลาด: ไม่โจมตีคู่แข่ง)
- ตาราง 3 คอลัมน์ × 4 แถว: ทำเองด้วยเครื่องมือสำเร็จรูป / จ้างเอเจนซี่ / woowey (คอลัมน์ตัวเองพื้นสีฟ้าอ่อน + ตัวหนา)
  - แถว: ใครลงมือ · ได้อะไรตอนจบ · อยากเพิ่มทีหลัง · หลังเปิดใช้
- **Race bar**: แถบแข่งความเร็ว (woowey 1 นาที = แถบสั้นสีน้ำเงิน vs 1–2 สัปดาห์ / 2–4 สัปดาห์ = แถบเทายาว) มี tabs สลับมุมเทียบ 3 แบบ
- กล่อง "เราทำให้ แต่คุณยังคุมได้" 4 ข้อ: แก้เองได้, สิทธิ์ทีม, สำรองข้อมูล, มีคนดูแล = ปิดข้อกังวล "ฝากคนอื่นทำแล้วจะคุมไม่ได้"

### 10) ราคา (`#pricing`)
| | AI Plus | AI Pro ⭐นิยมสุด | AI Max | AI Ultra (คุ้มสุด) |
|---|---|---|---|---|
| วางตำแหน่ง | หน้าร้านออนไลน์ | ระบบขายที่ทีมช่วยกันดูแล | ระบบทำงานของทั้งร้าน | แอปและระบบเฉพาะธุรกิจ |
| รายปี (ต่อเดือน) | ฿833 | ฿2,500 | ฿5,000 | ฿7,500 |
| รายเดือน (ขีดฆ่า) | ฿999 | ฿2,999 | ฿5,999 | ฿8,999 |
| "ใครใช้" | ลูกค้า | ลูกค้า + ทีม | ลูกค้า + ทีม + พนักงาน | ทุกคน ผ่านแอป |
| จำนวนระบบ | เว็บ + 1 | เว็บ + 3 | เว็บ + 5 | เว็บ + 10 |
| ส่งมอบ / ตอบกลับ | 1–7 วัน / 3 วัน | 1–2 สัปดาห์ / 2 วัน | 2–3 สัปดาห์ / 1 วัน | 2–4 สัปดาห์ / 4 ชม. |

เทคนิคที่ใช้:
- **ชื่อ section บอกตรรกะการแบ่งแพ็กเกจ** ("ราคาตามว่าใครใช้ระบบ") — ลูกค้าเลือกเองง่าย เพราะตอบแค่ว่า "ใครจะใช้"
- Toggle รายเดือน/รายปี **ค่าเริ่มต้นเป็นรายปี** → เห็นเลขต่ำสุดก่อน
- ราคารายเดือนขีดฆ่า = anchor, ป้ายสีเหลืองมะนาว "จ่าย 10 ได้ 12"
- แพ็กเกจแนะนำมี **กรอบรุ้งหมุน + เงาเรือง + ปุ่มดำ** ส่วนแพ็กเกจอื่นปุ่มเทา
- แต่ละการ์ดมีโครงเดียวกัน: ชื่อ → tagline → ราคา → ปุ่ม → กล่อง "+ สิ่งที่เพิ่ม" → ได้อะไร (4 ข้อ) → ตัวอย่างระบบ (5 ข้อ) → ส่งมอบ / ตอบกลับ
- "ทุกอย่างในแพ็กเกจก่อนหน้า" แล้วค่อยบอกส่วนเพิ่ม (ลดความยาว เทียบง่าย)
- มีลิงก์ "เปรียบเทียบราคา" ไปตารางละเอียดหน้าแยก (คนอยากละเอียดไปต่อได้ คนทั่วไปไม่ต้องเห็น)

### 11) FAQ (`#faq`)
14 ข้อ แบ่งหมวดตามความกังวลจริง (ถอดใจความ):
- **คืออะไร / ราคา / ใช้เวลานานไหม / ต้องทำเองไหม**
- **ไม่มีในรายการทำได้ไหม / ขั้นตอนงานเฉพาะทำได้ไหม** → ได้ ถ้าเกินแพ็กเกจจะเสนอราคาก่อนเริ่ม
- **แก้เองได้ไหม** → ได้ทุกแพ็กเกจ
- **เพิ่มทีหลังได้ไหม** → ต่อจากของเดิม ข้อมูลเดิมอยู่ครบ
- **หลังส่งมอบดูแลอะไร** → ปรับแก้รายเดือน, สำรองข้อมูล, แจ้งเวลาก่อนเริ่มงาน
- **ข้อมูลและโดเมนเป็นของใคร** → ของลูกค้า export ได้ฟรี ⭐ (ข้อนี้สำคัญมากสำหรับ SaaS)
- **ย้ายจากระบบเดิมได้ไหม** → ย้ายให้ฟรีในราคาแพ็กเกจ
- **AI คิดเงินยังไง** → เครดิตรายเดือน + ราคาเติม
- **เปลี่ยนแพ็กเกจได้ไหม** → ขึ้นมีผลทันที ลงมีผลรอบบิลถัดไป
- **จ่ายยังไง / สัญญาขั้นต่ำ** → บัตร/PromptPay, ขั้นต่ำ 3–6 เดือน

รูปแบบคำตอบ: **ขึ้นต้นด้วย "ได้"/"ไม่ต้อง"/"เป็นของคุณ" ก่อนเสมอ** แล้วค่อยอธิบาย 1–2 ประโยค · หัวข้อ FAQ ยังเขียนเป็น keyword ที่คนค้น Google (SEO)

### 12) บทความ
- 1 บทความเด่น (รูปใหญ่ + หมวด + วันที่ + เวลาอ่าน + คำโปรย) + 4 บทความย่อ
- หัวข้อบทความ = ปัญหาเจ้าของธุรกิจ ไม่ใช่โปรโมตสินค้า

### 13) Final CTA + Footer
- ริบบิ้นรูปถ่ายธุรกิจโค้งเป็นคลื่นลอยอยู่บนหัว (3D) → หัวเรื่องเดียวกับ hero (ปิดวงจร) → ประโยคสัญญาว่าตอบใน 24 ชม. → ปุ่ม "บอกเรา" (ขอบรุ้ง) + "ดูราคา"
- 3 จุดเด่นสุดท้ายแบบไอคอน: เห็นใน 1 นาที / จ่ายรายเดือน / มีทีมดูแล
- โลโก้ตัวใหญ่สีเทาจางเต็มความกว้าง (brand moment)
- กล่อง "คุยกับเราได้เลย": LINE, อีเมล, ฟอร์ม + **ตาราง "สถานะ"** (ระบบทำงานปกติ ●, ตอบกลับ, เห็นของจริง, ส่งมอบ, ราคาเริ่ม) = สรุป promise ทั้งหน้าในกล่องเดียว ดูน่าเชื่อถือแบบ status page
- Footer 5 คอลัมน์: บริการ / สำหรับธุรกิจ / บริษัท / ข้อกฎหมาย / ตั้งค่า (ภาษา + ธีมสว่าง/มืด)

<a id="a4"></a>
## A4. เทคนิคการเขียน Copy

| เทคนิค | ตัวอย่างลักษณะที่เขาใช้ | ใช้กับ 2day ยังไง |
|---|---|---|
| **หัวเรื่องสั้น ขึ้นบรรทัดใหม่ตามจังหวะพูด** | หัวเรื่อง 2–3 บรรทัด บรรทัดละ 2–4 คำ | ตัดบรรทัดตรงจุดที่คนจะหยุดหายใจ |
| **ป้ายเล็ก (eyebrow) เหนือหัวเรื่อง** | คำ 2–3 คำสีเทาบอกหมวดของ section | เช่น "เริ่มยังไง", "ผู้ช่วย AI", "เทียบกันชัด ๆ" |
| **เสียงลูกค้า (Voice of Customer)** | ประโยคในเครื่องหมายคำพูด เขียนแบบเจ้าของร้านพูดจริง | ใช้ประโยค HR/เจ้าของกิจการพูดจริง ("สิ้นเดือนทีไร HR นั่งรวม Excel 3 วัน") |
| **ตัวเลขแทนคำคุณศัพท์** | 1 นาที, 12 คิว, 9 คน, ฿200 | "ปิดเงินเดือน 80 คนใน 15 นาที" (ใช้ตัวเลขที่ทำได้จริงเท่านั้น) |
| **เรา/คุณ** | "คุณบอก เราทำ" | "คุณอนุมัติ 2day คำนวณ" |
| **ไม่ใช้ศัพท์เทคนิค** | ไม่มีคำว่า CMS, API, workflow ใน copy หลัก | แทน "ESS" ด้วย "พนักงานดูสลิปและลางานเองจากมือถือ" |
| **ตั้ง expectation ตรงไปตรงมา** | บอกชัดว่าเห็นตัวอย่างเร็ว แต่งานเต็มกี่วัน | บอกเวลา setup จริง + สิ่งที่ลูกค้าต้องเตรียม |
| **ปิดความเสี่ยงก่อนถูกถาม** | ข้อมูลเป็นของคุณ, แก้เองได้, สำรองทุกวัน | ข้อมูลอยู่ในไทย/ไม่ออกนอกบ้าน, export ได้, ถูกกฎหมายแรงงาน/ภาษี |
| **ชิปสุดท้าย "ไม่อยู่ในนี้ก็บอกได้"** | ทุกลิสต์จบด้วยการเปิดประตู | "เงื่อนไขบริษัทคุณพิเศษกว่านี้? ตั้งค่าได้" |
| **CTA เป็นคำกริยาเดียวกันทั้งหน้า** | ใช้คำเดียวตลอด ทั้ง nav, hero, ราคา, ท้ายหน้า | เลือกคำเดียวให้ 2day แล้วใช้ซ้ำทุกจุด |
| **ประโยคชื่อ section = ข้อสรุป** | หัว section บอก "ข้อสรุป" ไม่ใช่ "หมวดหมู่" | "เริ่มจาก HR แล้วค่อยต่อบัญชี" ดีกว่า "โมดูลของเรา" |

<a id="a5"></a>
## A5. Design System

**Typography**
- Display: Poppins 600, letter-spacing -0.02em, line-height 1.25
- H1 hero: 40px (มือถือ, จำกัดด้วย `min(2.5rem, 8.7vw)`) → 56px (sm) → 72px (lg)
- Body: Geist + IBM Plex Sans Thai, สีเทา `#525252` สำหรับคำอธิบาย
- Eyebrow: ตัวเล็ก ~12px สีเทา อยู่เหนือหัวเรื่อง

**สีและพื้นผิว**
- 90% ขาว/ดำ/เทา → ทำให้สีรุ้งและพาสเทล "เด่น" ทุกครั้งที่โผล่
- Rainbow stops: น้ำเงินเข้ม → ม่วง → ชมพู → แดง → เขียวมะนาว → ฟ้าอมเขียว → วนกลับน้ำเงิน
- การ์ดแต่ละใบใช้ไล่สีพาสเทลคนละโทน (ม่วงอ่อน, ชมพูอ่อน, มิ้นต์, เหลืองมะนาวอ่อน)
- Radius การ์ด 16px, ปุ่ม/ชิป เต็มวง (9999px)
- ปุ่มหลัก: เงา 3 ชั้น (ไฮไลต์ขอบบนด้านใน + เงาขอบล่างด้านใน + เงาฟุ้งสีเดียวกับปุ่ม) → ดูนูนแบบ tactile

**Layout**
- คอนเทนต์อยู่ใน "กรอบ" กว้างคงที่ที่มีเส้นขอบซ้าย-ขวาบาง ๆ + **เส้นประคั่นแต่ละ section** (`border-t border-dashed`) ให้ความรู้สึกเป็น "เอกสารออกแบบ/พิมพ์เขียว"
- เว้นที่ว่างแนวตั้งเยอะ (py-24 → py-32)
- หัวเรื่องจัดกลางใน section แนะนำ, จัดซ้ายใน section ที่มีเนื้อหาสองฝั่ง

**Mock UI**
- ทุก mock เป็น HTML/CSS จริง (ไม่ใช่ภาพนิ่ง) → คมทุกจอ, แปลภาษาได้, animate ได้
- หน้าต่างมีจุด 3 สี (แดง/เหลือง/เขียว) + แถบ URL = รู้ทันทีว่าเป็น "แอป/เว็บจริง"
- ใช้ข้อมูลสมมติที่สมจริงและสอดคล้องกันทั้งหน้า (ชื่อร้าน, ชื่อสาขา, ชื่อลูกค้า, ราคา)

---

# B. Animation Catalog

> ทุกตัวด้านล่าง: **เห็นอะไร → ทำงานเมื่อไหร่ → ค่าที่ใช้ → วิธีทำเอง** (โค้ดเขียนใหม่ ใช้ได้กับ Next.js + Tailwind + Motion)

<a id="b0"></a>
## B0. ฐานรากที่ต้องตั้งก่อน

```bash
npm i motion lenis
npm i three   # เฉพาะถ้าจะทำกำแพงรูป 3D (B4, B19)
```

**Smooth scroll ด้วย Lenis** (ทำให้ทุก scroll animation ลื่นเหมือนกัน)
```tsx
// app/providers/smooth-scroll.tsx
'use client'
import { useEffect } from 'react'
import Lenis from 'lenis'

export function SmoothScroll() {
  useEffect(() => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const lenis = new Lenis({ lerp: 0.1, smoothWheel: true })
    let id = 0
    const raf = (t: number) => { lenis.raf(t); id = requestAnimationFrame(raf) }
    id = requestAnimationFrame(raf)
    return () => { cancelAnimationFrame(id); lenis.destroy() }
  }, [])
  return null
}
```

**Easing มาตรฐาน 2 ตัวที่ใช้ทั้งหน้า**
```css
:root {
  --ease-out-soft: cubic-bezier(.22, 1, .36, 1);   /* เข้าเร็ว ออกนุ่ม ใช้กับ reveal ทั่วไป */
  --ease-spring: cubic-bezier(.34, 1.56, .64, 1);  /* เด้งเกินนิดหนึ่ง ใช้กับตัวอักษร/ชิป */
}
```

**Reduced motion (บังคับมี)**
```css
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; }
}
```

<a id="b1"></a>
## B1. หัวเรื่องตกลงมาทีละตัวพร้อม blur (Hero headline)

- **เห็น:** ตัวอักษรตกจากด้านบน ~40px, เบลอ → ชัด, เด้งเลยลงไปนิดแล้วกลับ
- **ค่า:** ทีละตัวห่าง 80ms, ตัวละ 1s, keyframe 3 จุด (0% เบลอ 10px อยู่สูง / 50% โปร่ง 70% เบลอ 5px ต่ำกว่าที่นิดหนึ่ง / 100% ปกติ), easing แบบสปริง
- **ภาษาไทยต้องระวัง:** ต้องตัดตาม "grapheme" ไม่ใช่ตามตัวอักษร ไม่งั้นสระบน/ล่าง/วรรณยุกต์จะหลุดจากพยัญชนะ (เขาจับ "ด้" เป็นก้อนเดียว)

```tsx
'use client'
export function StaggerTitle({ text, step = 80 }: { text: string; step?: number }) {
  const seg = new Intl.Segmenter('th', { granularity: 'grapheme' })
  let i = 0
  return (
    <h1 className="text-center font-semibold tracking-[-0.02em] text-[min(2.5rem,8.7vw)] sm:text-[3.5rem] lg:text-[4.5rem]">
      {text.split(' ').map((word, w) => (
        <span key={w} className="inline-block whitespace-nowrap">
          {[...seg.segment(word)].map(({ segment }) => (
            <span key={i} className="drop-char" style={{ ['--i' as any]: i++ }}>{segment}</span>
          ))}
          {' '}
        </span>
      ))}
    </h1>
  )
}
```
```css
@keyframes drop-blur {
  0%   { opacity: 0;  filter: blur(10px); transform: translateY(-0.55em); }
  50%  { opacity: .7; filter: blur(5px);  transform: translateY(0.07em); }
  100% { opacity: 1;  filter: none;       transform: none; }
}
.drop-char {
  display: inline-block;
  animation: drop-blur 1s var(--ease-spring) both;
  animation-delay: calc(var(--i) * 80ms);
}
```

## B2. ขอบรุ้งหมุน + แสงเรือง (ปุ่ม CTA, กล่องแชท, การ์ดราคาแนะนำ)

- **เห็น:** เส้นขอบไล่สีรุ้งหมุนรอบตัว และมีแสงฟุ้งสีรุ้งด้านหลัง
- **หลักการ:** ใช้ `@property` ประกาศตัวแปรมุม (`<angle>`) เพื่อให้ animate ค่ามุมของ `conic-gradient` ได้ แล้วซ้อนพื้นหลัง 2 ชั้น (สีพื้นใน padding-box + รุ้งใน border-box) ส่วนแสงฟุ้งใช้ `::before` ที่ blur
- **ความเร็วที่เขาใช้:** ปุ่ม 6s, ปุ่มราคา 10s, การ์ดราคา 12s (ยิ่งใหญ่ยิ่งช้า)
- **3 ระดับความแรง:** ปกติ (glow จาง) → hover (ขยายออก, ชัดขึ้น) → focus/พิมพ์อยู่ (เส้นขอบรุ้งเต็ม + glow แรงสุด)

```css
@property --angle { syntax: '<angle>'; inherits: false; initial-value: 0deg; }
@keyframes spin-angle { to { --angle: 360deg; } }

:root { --brand-stops: #2f5bff, #8b5cf6, #ec4899, #f97316, #a3e635, #2dd4bf, #2f5bff; } /* เปลี่ยนเป็นสีแบรนด์ 2day */

.glow-wrap { position: relative; isolation: isolate; }  /* ใส่ที่ตัวห่อ */
.glow-border {
  --bg: #fff; --w: 1.5px; --speed: 8s; --glow: .4; --blur: 16px;
  position: relative;
  border: var(--w) solid transparent;
  background:
    linear-gradient(var(--bg), var(--bg)) padding-box,
    conic-gradient(from var(--angle), var(--brand-stops)) border-box;
  animation: spin-angle var(--speed) linear infinite;
}
.glow-border::before {
  content: ''; position: absolute; inset: calc(-1 * var(--w)); z-index: -1;
  border-radius: inherit; pointer-events: none;
  background: conic-gradient(from var(--angle), var(--brand-stops));
  filter: blur(var(--blur)); opacity: var(--glow);
  animation: spin-angle var(--speed) linear infinite;
  transition: opacity .22s ease, filter .22s ease, inset .22s ease;
}
.glow-border:hover::before { inset: -10px; opacity: .45; filter: blur(32px); }
.glow-border:focus-within::before { inset: -16px; opacity: .62; filter: blur(44px); }
```
> Tip: กล่องแชทในสถานะปกติ "ไม่ต้อง" มีเส้นขอบรุ้ง แค่ glow จาง ๆ พอ ค่อยโชว์เส้นขอบเต็มตอนผู้ใช้คลิกพิมพ์ = ให้รางวัลกับการกระทำ

## B3. Placeholder พิมพ์ตัวอย่างวนเอง (กล่องแชท hero)

- **เห็น:** ข้อความตัวอย่างค่อย ๆ พิมพ์ทีละตัว → ค้าง → ลบ → ตัวอย่างใหม่ (คนละประเภทธุรกิจ)
- **ทำงาน:** ตอนกล่องว่างและไม่ได้โฟกัสเท่านั้น

```tsx
'use client'
import { useEffect, useState } from 'react'
export function useTypewriter(lines: string[], { type = 45, hold = 1800, erase = 18 } = {}) {
  const [txt, setTxt] = useState('')
  useEffect(() => {
    let li = 0, ci = 0, del = false, t: any
    const tick = () => {
      const full = lines[li]
      ci += del ? -1 : 1
      setTxt(full.slice(0, ci) + (del ? '' : '…'))
      if (!del && ci === full.length) { del = true; t = setTimeout(tick, hold); return }
      if (del && ci === 0) { del = false; li = (li + 1) % lines.length }
      t = setTimeout(tick, del ? erase : type)
    }
    t = setTimeout(tick, 600)
    return () => clearTimeout(t)
  }, [lines])
  return txt
}
// <textarea placeholder={focused || value ? 'เล่าสิ่งที่อยากได้...' : typed} />
```

## B4. กำแพงรูปโค้ง 3D ที่ไหลตลอด (ฐาน hero)

- **เห็น:** รูปการ์ดแนวตั้ง ~30 ใบ เรียงบนส่วนโค้งของ "กระบอก" โดยกล้องอยู่ข้างใน → ขอบซ้ายขวาใหญ่และหันเข้าหาเรา ตรงกลางเล็กและไกล ไหลไปทางข้างช้า ๆ ตลอด ขอบล่างจางเข้าพื้นขาว
- **ทำด้วย:** Three.js (WebGL2), canvas ทับเต็ม section แบบ `pointer-events: none`
- **ทางเลือกที่เบากว่า:** ถ้าไม่อยากใช้ Three.js ทำด้วย CSS 3D ได้ (`perspective` + `rotateY` ต่อใบ + `translateZ` ติดลบ)

**แบบ CSS 3D (เบา, พอใช้ได้ 80%)**
```tsx
export function CurvedWall({ images }: { images: string[] }) {
  const n = images.length, arc = 140 /* องศาที่กางออก */, r = 900
  return (
    <div className="pointer-events-none absolute inset-x-0 bottom-0 h-[42vh] [perspective:900px] overflow-hidden
                    [mask-image:linear-gradient(to_top,transparent,black_35%)]">
      <div className="wall-spin absolute left-1/2 top-1/2 [transform-style:preserve-3d]">
        {images.concat(images).map((src, i) => {
          const a = -arc / 2 + (i % n) * (arc / n) + (i >= n ? arc : 0)
          return (
            <img key={i} src={src} alt="" loading="lazy"
              className="absolute h-[220px] w-[150px] -translate-x-1/2 -translate-y-1/2 rounded-xl object-cover"
              style={{ transform: `rotateY(${a}deg) translateZ(${-r}px) rotateY(180deg)` }} />
          )
        })}
      </div>
    </div>
  )
}
```
```css
@keyframes wall-spin { to { transform: rotateY(-140deg); } }
.wall-spin { animation: wall-spin 60s linear infinite; }
```
**แบบ Three.js (แบบที่ woowey ใช้)** — หลักการ: สร้าง `PlaneGeometry` ต่อรูป วางที่มุม θ บนวงกลมรัศมี R (`x = sin θ·R, z = -cos θ·R`), ให้ `lookAt(0,0,0)`, กล้อง `PerspectiveCamera` อยู่ที่ศูนย์กลาง, ทุกเฟรมเพิ่ม θ เล็กน้อย + เพิ่มตามความเร็วการเลื่อนจอ, โหลด texture แบบ lazy, หยุด render เมื่อ section ไม่อยู่ในจอ (IntersectionObserver)

## B5. พื้นลายจุด (dot grid) จาง ๆ

- **เห็น:** จุดเล็ก ๆ เป็นตาราง จางลงตามระยะจากกลาง
- **ทำง่ายสุดด้วย CSS ล้วน** (ไม่ต้อง canvas):
```css
.dot-grid {
  background-image: radial-gradient(#0a0a0a22 1px, transparent 1.2px);
  background-size: 18px 18px;
  mask-image: radial-gradient(ellipse 60% 50% at 50% 60%, black, transparent 75%);
}
```

## B6. Nav ลอย + โลโก้หดเมื่อเลื่อน

```tsx
'use client'
import { motion, useScroll, useMotionValueEvent } from 'motion/react'
import { useState } from 'react'
export function Nav() {
  const { scrollY } = useScroll()
  const [compact, setCompact] = useState(false)
  useMotionValueEvent(scrollY, 'change', v => setCompact(v > 120))
  return (
    <nav className="fixed inset-x-4 top-4 z-50 flex justify-between">
      <div className="flex items-center gap-4 rounded-xl bg-neutral-950 px-3 py-2 text-white shadow-lg">
        <Logo />
        <motion.span animate={{ width: compact ? 0 : 'auto', opacity: compact ? 0 : 1 }}
          className="overflow-hidden whitespace-nowrap font-semibold">2day</motion.span>
        {/* เมนู */}
      </div>
      <div className="glow-wrap"><a className="glow-border rounded-xl bg-neutral-950 px-4 py-2 text-white [--bg:#0a0a0a]">ทดลองใช้</a></div>
    </nav>
  )
}
```

## B7. ข้อความเข้มขึ้นทีละคำตามการเลื่อน (Scroll text fill)

- **เห็น:** ประโยคยาวสีเทาอ่อน → คำค่อย ๆ เป็นสีดำตามตำแหน่งการเลื่อน
```tsx
'use client'
import { motion, useScroll, useTransform, MotionValue } from 'motion/react'
import { useRef } from 'react'
export function ScrollFill({ text }: { text: string }) {
  const ref = useRef(null)
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start 80%', 'start 25%'] })
  const words = text.split(' ')
  return (
    <p ref={ref} className="mx-auto max-w-3xl text-center text-4xl font-semibold leading-snug">
      {words.map((w, i) => <Word key={i} p={scrollYProgress} range={[i / words.length, (i + 1) / words.length]}>{w}</Word>)}
    </p>
  )
}
function Word({ p, range, children }: { p: MotionValue<number>; range: [number, number]; children: string }) {
  const opacity = useTransform(p, range, [0.18, 1])
  return <motion.span style={{ opacity }}>{children} </motion.span>
}
```
> ภาษาไทยไม่มีเว้นวรรคระหว่างคำ → ตัดด้วย `new Intl.Segmenter('th', { granularity: 'word' })` แทน `split(' ')`

## B8. Sticky section + หน้าต่างแอปซูมเข้าเต็มจอ

- **เห็น:** หน้าต่างแอปเล็ก (~35% ของจอ) บนพื้นท้องฟ้า → ขยายจนเต็ม → เนื้อหาในแอปเริ่มเล่น
- **โครง:** section สูง 300–320svh, ข้างในมี `div` sticky สูง 100svh; ใช้ `scrollYProgress` ของ section ควบคุม scale

```tsx
'use client'
import { motion, useScroll, useTransform } from 'motion/react'
import { useRef } from 'react'
export function ZoomStory({ children }: { children: React.ReactNode }) {
  const ref = useRef(null)
  const { scrollYProgress: p } = useScroll({ target: ref, offset: ['start start', 'end end'] })
  const scale   = useTransform(p, [0.10, 0.40], [0.35, 1])
  const radius  = useTransform(p, [0.10, 0.40], [24, 0])
  const quoteOp = useTransform(p, [0.00, 0.12, 0.22], [1, 1, 0])
  const titleOp = useTransform(p, [0.38, 0.45], [0, 1])
  return (
    <section ref={ref} className="relative h-[320svh]">
      <div className="sticky top-0 h-svh overflow-hidden bg-sky-100">
        {/* ฉากหลัง: ท้องฟ้า/เมฆ (ภาพหรือ gradient ก็พอ) */}
        <motion.div style={{ opacity: quoteOp }} className="absolute inset-x-0 top-24">{/* ประโยคโจทย์ (B7) */}</motion.div>
        <motion.h2 style={{ opacity: titleOp }} className="absolute inset-x-0 top-16 text-center text-5xl font-semibold">{/* หัวเรื่องใหม่ */}</motion.h2>
        <motion.div style={{ scale, borderRadius: radius }} className="absolute inset-x-[4vw] bottom-0 top-[22vh] origin-center overflow-hidden bg-white shadow-2xl">
          {children /* = แอปจำลอง + timeline B9/B10 */}
        </motion.div>
      </div>
    </section>
  )
}
```
> เมฆของ woowey เป็น WebGL shader แยก — ถ้าไม่อยากทำ ใช้ภาพเมฆ PNG โปร่งใส 2–3 ชั้นเลื่อน parallax ช้า ๆ ก็ได้ผลใกล้กัน

## B9. พิมพ์โจทย์อัตโนมัติ → ส่ง → ไฮไลต์คีย์เวิร์ด → "แตกเป็น N งาน"

- **ลำดับเวลา (ประมาณ):** พิมพ์ 40ms/ตัว → ค้าง 0.6s → กดส่ง (ปุ่มยุบ) → บับเบิลขึ้น → ไฮไลต์คีย์เวิร์ดทีละคำห่าง 250ms → บรรทัดสถานะพร้อมไอคอน ✓ → การ์ดงานเลื่อนขึ้น
- **หัวใจ:** เขียนเป็น **timeline / state machine** แล้วเริ่มเล่นเมื่อ section เข้าจอ (`useInView`) หยุดเมื่อออก

```tsx
'use client'
import { useEffect, useState } from 'react'
import { useInView } from 'motion/react'

type Step = { at: number; set: Partial<DemoState> }
type DemoState = { typed: number; sent: boolean; hl: number; split: boolean; active: number; progress: number[] }

export function useTimeline(ref: React.RefObject<Element>, steps: Step[], init: DemoState, loop = true) {
  const inView = useInView(ref, { amount: 0.5 })
  const [s, setS] = useState(init)
  useEffect(() => {
    if (!inView) return
    const timers = steps.map(st => setTimeout(() => setS(prev => ({ ...prev, ...st.set })), st.at))
    const total = Math.max(...steps.map(s => s.at)) + 3000
    const again = loop ? setTimeout(() => setS(init), total) : undefined
    return () => { timers.forEach(clearTimeout); if (again) clearTimeout(again) }
  }, [inView, s === init])
  return s
}
```
ไฮไลต์คีย์เวิร์ด: เก็บ index ของคีย์เวิร์ดในประโยค แล้ว render เป็น `<mark>` พร้อม `transition: background-color .4s` เมื่อ `hl >= n`

## B10. การ์ดงาน + หน้าต่างย่อยเด้งออกมา "คลิกเอง"

- **การ์ดงาน:** ป้ายสถานะ 3 สถานะ (รอคิว เทา → กำลังทำ x% น้ำเงิน → ✓ เสร็จแล้ว), progress bar, ช่องรูปว่างแบบ skeleton → แทนที่ด้วย thumbnail เมื่อเสร็จ
- **หน้าต่างเด้ง:** ใช้ `layoutId` ของ Motion ให้ "หน้าต่างใหญ่" กับ "thumbnail ในการ์ด" เป็นชิ้นเดียวกัน → Motion ทำ morph ให้อัตโนมัติ (ขยายออกจากการ์ด แล้วหดกลับเข้าการ์ด)
- **เคอร์เซอร์/การคลิกปลอม:** ในหน้าต่าง ทุก ~700ms เปลี่ยน state ปุ่มที่ "ถูกเลือก" (สาขา → คน → เวลา → ปุ่มจ่าย) + ripple เล็ก ๆ ตรงจุดคลิก
- **คีย์เวิร์ดที่ผูกกับงาน** ในประโยคด้านบนไฮไลต์เข้มขึ้นเมื่อการ์ดนั้น active → ผู้ดูเชื่อมโยง "คำที่พูด" กับ "ของที่ได้"

```tsx
import { motion, AnimatePresence, LayoutGroup } from 'motion/react'
<LayoutGroup>
  {tasks.map((t, i) => (
    <div key={t.id} className="w-72 shrink-0 rounded-2xl border bg-white p-4">
      <Status state={t.state} pct={t.pct} />
      <h4 className="font-medium">{t.title}</h4>
      <div className="mt-2 h-1 rounded bg-neutral-100"><div className="h-1 rounded bg-blue-600 transition-[width] duration-500" style={{ width: `${t.pct}%` }} /></div>
      {t.state === 'done'
        ? <motion.img layoutId={`win-${t.id}`} src={t.thumb} className="mt-3 h-32 w-full rounded-xl object-cover" />
        : <div className="mt-3 h-32 rounded-xl bg-neutral-100 animate-pulse" />}
    </div>
  ))}
  <AnimatePresence>
    {active && active.state === 'working' && (
      <motion.div layoutId={`win-${active.id}`} className="absolute inset-x-[10%] top-[18%] z-10 rounded-2xl bg-white shadow-2xl"
        transition={{ type: 'spring', stiffness: 220, damping: 28 }}>
        <MiniApp kind={active.kind} step={active.step} />
      </motion.div>
    )}
  </AnimatePresence>
</LayoutGroup>
```
แถวการ์ดเลื่อนไปงานถัดไปด้วย `animate={{ x: -activeIndex * (cardWidth + gap) }}`

## B11. Tabs ที่หมุนเอง (ธุรกิจแบบคุณ)

- เปลี่ยน tab อัตโนมัติทุก ~5–6s เมื่ออยู่ในจอ, หยุดหมุนเมื่อผู้ใช้กดเอง/hover
- พื้น tab ที่เลือกเป็น "ก้อน" สีขาวเลื่อนตาม (`layoutId="seg-pill"`)
- เนื้อหาเปลี่ยนด้วย crossfade + ขยับขึ้น 8px; พื้นการ์ดเปลี่ยนสีไล่ระดับตาม tab

```tsx
<div className="inline-flex rounded-full bg-neutral-100 p-1">
  {tabs.map((t, i) => (
    <button key={t} onClick={() => { setI(i); setAuto(false) }} className="relative px-4 py-1.5 text-sm">
      {i === idx && <motion.span layoutId="seg-pill" className="absolute inset-0 rounded-full bg-white shadow" />}
      <span className="relative">{t}</span>
    </button>
  ))}
</div>
```

## B12. Reveal เมื่อเลื่อนมาเห็น (ใช้ทั้งหน้า)

- **ค่า:** เลื่อนขึ้น 16px (บางจุด -18px = ตกลงมา), scale ได้, ระยะ 0.8–1.1s, easing `--ease-out-soft`, หน่วง 0.15s/0.3s ไล่กันเป็นชั้น
- เขาใช้ **CSS scroll-driven animation** (ไม่ต้องใช้ JS) + fallback

```css
@keyframes reveal-in { from { opacity: 0; transform: translateY(var(--ry, 16px)) scale(var(--rs, 1)); } }

/* เล่นครั้งเดียวตอนโหลด (hero) */
.reveal { animation: reveal-in var(--rd, .8s) var(--ease-out-soft) var(--rdelay, 0s) both; }

/* ผูกกับการเลื่อน: ปรากฏเต็มเมื่อ element เข้าจอไปครึ่งทาง */
@supports (animation-timeline: view()) {
  .reveal-view {
    animation: reveal-in linear both;
    animation-timeline: view();
    animation-range: entry 0% entry 50%;
  }
}
```
```html
<p class="reveal [--rdelay:.3s]">...</p>
<div class="reveal-view [--ry:24px]">...</div>
```

## B13. แชท AI จำลองที่เล่นวน (มีปุ่มอนุมัติ)

- ลำดับ: ข้อความผู้ใช้เด้งเข้าจากขวา → จุด 3 จุด "กำลังพิมพ์" 0.8–1.2s → คำตอบ AI → (บางรอบ) **การ์ดข้อเสนอ + ปุ่มอนุมัติ** → ปุ่มถูก "กด" → ข้อความยืนยันสีเขียว → เลื่อนลงอัตโนมัติ → จบแล้วล้างวนใหม่
- ใช้ `useTimeline` ตัวเดียวกับ B9; ข้อความเข้าด้วย `initial={{opacity:0,y:8}} animate={{opacity:1,y:0}}`
- ช่องพิมพ์ด้านล่างมี glow รุ้ง (B2) ตลอด = สื่อว่า "AI กำลังทำงาน"

## B14. พื้นกระเบื้องเอียง 3D (ความสามารถทั้งหมด)

```tsx
<div className="relative h-[460px] overflow-hidden [perspective:1100px]
                [mask-image:linear-gradient(to_bottom,transparent,black_20%,black_80%,transparent)]">
  <div className="tile-floor grid grid-cols-8 gap-4 [transform:rotateX(52deg)_rotateZ(-8deg)] origin-center">
    {features.map((f, i) => (
      <div key={f.name} className="aspect-[4/3] rounded-2xl p-3 text-xs shadow-sm transition-transform hover:-translate-y-2"
           style={{ background: pastel[i % pastel.length] }}>
        <f.Icon className="mb-1 size-5" />{f.name}
      </div>
    ))}
    <div className="aspect-[4/3] rounded-2xl border-2 border-dashed p-3 text-xs">อะไรก็ตั้งค่าได้</div>
  </div>
</div>
```
```css
@keyframes floor-drift { to { transform: rotateX(52deg) rotateZ(-8deg) translateY(-120px); } }
.tile-floor { animation: floor-drift 30s linear infinite alternate; }
```

## B15. Stepper ที่เพิ่มโมดูลทีละอัน (เริ่มเล็กแล้วโต)

- ทุก ~2.5s: ขั้นปัจจุบันได้ ✓ → ขั้นถัดไปไฮไลต์ (พื้นเทาอ่อน + คำอธิบายขยายออก) → การ์ดขวาเพิ่มแถวใหม่ด้วย `AnimatePresence` (height 0 → auto) + ป้าย "เพิ่มใหม่" ที่จางหายหลัง 2s → avatar stack เพิ่ม 1 วง
- แสงเรืองหลังการ์ดเปลี่ยนสีตามขั้น (transition `background` 1s)
- บรรทัดท้ายการ์ด "ข้อมูลชุดเดิม" คงที่ไม่ขยับ → ข้อความแฝง "ทุกอย่างเปลี่ยน แต่ข้อมูลไม่หาย"

## B16. Race bars (เปรียบเทียบความเร็ว)

```tsx
const rows = [{ name: '2day', v: 1, label: '15 นาที', me: true }, { name: 'Excel + มือ', v: 18, label: '2–3 วัน' }, { name: 'ระบบเดิม', v: 10, label: '1 วัน' }]
<motion.div whileInView="go" initial="idle" viewport={{ once: false, amount: .6 }}>
  {rows.map(r => (
    <div key={r.name} className="grid grid-cols-[140px_1fr_90px] items-center gap-4 border-b py-3">
      <span>{r.name}</span>
      <motion.div variants={{ idle: { width: 0 }, go: { width: `${(r.v / 20) * 100}%` } }}
        transition={{ duration: r.me ? .4 : 1.6, ease: [.22, 1, .36, 1] }}
        className={`h-3 rounded ${r.me ? 'bg-blue-600' : 'bg-neutral-200'}`} />
      <span className="text-right text-sm">{r.label}</span>
    </div>
  ))}
</motion.div>
```
> เคล็ด: ให้แถบของเรา "วิ่งจบก่อน" (duration สั้นกว่า) ตาจะเห็นว่าเราชนะ แม้แถบจะสั้นกว่า

## B17. การ์ดราคาแนะนำ

- ใช้ `.glow-border` (B2) กับ `--speed: 12s; --glow: .3; --blur: 18px; --w: 1px`
- ปุ่มของแพ็กเกจนี้เป็นปุ่มดำ + glow รุ้ง, แพ็กเกจอื่นปุ่มเทา
- ป้าย "นิยมสุด" เป็นชิปดำขอบรุ้งเล็ก ๆ

## B18. FAQ accordion (เปิดได้ทีละข้อ)

- คลิกข้อใหม่ → ข้อเก่าปิด, ไอคอน + หมุนเป็น ×, เนื้อหาขยายด้วย `height: auto` (Motion) หรือ CSS `grid-template-rows: 0fr → 1fr`
```css
.faq-body { display: grid; grid-template-rows: 0fr; transition: grid-template-rows .35s var(--ease-out-soft); }
.faq-item[data-open] .faq-body { grid-template-rows: 1fr; }
.faq-body > div { overflow: hidden; }
```

## B19. ริบบิ้นรูปคลื่น 3D (CTA ท้ายหน้า)

- รูปการ์ดเรียงตามเส้นโค้ง sine (ขึ้น-ลง-ขึ้น) แต่ละใบเอียงตามความชันของเส้น และไหลไปตามเส้นตลอดเวลา
- CSS แบบง่าย: คำนวณตำแหน่งต่อใบ `y = A·sin(kx + t)`, `rotate = atan(A·k·cos(kx + t))` อัปเดตด้วย `requestAnimationFrame` (ถ้า ≤ 30 ใบ ใช้ transform ธรรมดาได้ ไม่ต้อง WebGL)

## B20. Micro-interactions เล็ก ๆ ที่ทำให้ดูแพง

- ปุ่มหลักมีเงา 3 ชั้น + hover ยกขึ้น 1px
- ลิงก์ "ดูราคา ›" ลูกศรขยับขวา 2px ตอน hover
- Skeleton shimmer ในช่องรูปก่อนโหลด (`background-size: 200%` + เลื่อน `background-position` 1.6s)
- ข้อความ loading แบบ shimmer วิ่งผ่านตัวอักษร (`background-clip: text`)
- จุดเขียว "ระบบทำงานปกติ" มี ping animation
- สลับธีมมืด/สว่างได้ (ทุก token มีค่าสำหรับ `.dark`)

---

# C. แปลงมาใช้กับ 2day (AI ERP)

> **อัปเดต:** ตอนนี้ 2day เป็น **ERP ที่มี AI** ครอบคลุม HR, จัดซื้อจัดจ้าง, ขายและใบเสนอราคา, บัญชีและการเงิน, Project management และอื่น ๆ ส่วน C จึงเขียนใหม่ให้ขาย "ทั้งบริษัท" ไม่ใช่แค่ HR
> รายชื่อโมดูลในเอกสารนี้อิงจากแผน 2day Suite ที่เคยวางไว้ ให้ตัดหรือเพิ่มให้ตรงกับของที่ใช้งานได้จริงก่อนขึ้นเว็บ

<a id="c1"></a>
## C1. ความต่างที่ต้องรู้ก่อนลอก

| | woowey | 2day |
|---|---|---|
| สินค้า | บริการทำเว็บ/ระบบให้ (done-for-you) + AI | **AI ERP สำเร็จรูป** — HR · จัดซื้อจัดจ้าง · ขาย/ใบเสนอราคา · บัญชี/การเงิน · คลัง · โปรเจกต์ ในระบบเดียว |
| ผู้ซื้อ | เจ้าของร้าน/SME | เจ้าของกิจการ SME–กลาง, ผู้จัดการฝ่าย (HR, จัดซื้อ, บัญชี, ขาย, PM) |
| ความกลัวหลัก | "ทำเว็บยุ่ง แพง ช้า" | **"ERP ยาก"**: ติดตั้งนานเป็นเดือน, ต้องเทรนทั้งบริษัท, ฟอร์มเยอะ, แพง, ย้ายข้อมูลลำบาก, คนไม่ยอมใช้ |
| การกระทำใน hero | "บอกเรา" ว่าอยากได้อะไร | **"พิมพ์บอก 2day"** ว่าอยากให้ทำอะไร แล้วเห็นงานเสร็จตรงหน้า |
| หลักฐานความง่าย | เห็นเว็บใน 1 นาที | **เห็นเอกสารจริงในไม่กี่วินาที** (ใบเสนอราคา, PR/PO, ใบลา, รายงานโปรเจกต์) |
| โมเดลราคา | ต่อร้าน/เดือน ตามคนที่ใช้ | ต่อผู้ใช้ และ/หรือต่อพนักงาน (HR) + เลือกแอปที่เปิดใช้ |

**ข้อสรุปเชิงกลยุทธ์:** คำว่า "ERP" ทำให้คนคิดถึงระบบใหญ่ ยาก และแพง หน้าเว็บ 2day จึงต้องทำงานเดียวให้ได้ คือ **พิสูจน์ด้วยตาว่ามันง่าย** ซึ่ง AI คือหลักฐานที่ดีที่สุด เพราะผู้ใช้แค่พิมพ์ภาษาพูดแล้วได้เอกสารจริงกลับมา กลไก "บอกเรา" ของ woowey จึงแปลงมาเป็น "พิมพ์บอก 2day" ได้พอดี

**Positioning ประโยคเดียว (ร่าง):** `ERP ครบทุกแผนก ที่ใช้งานด้วยการพิมพ์บอก`

**Slogan:** `งานวันนี้ จบวันนี้` (TH) · `Built for 2day. Ready for tomorrow.` (EN)
**Tagline รอง (เลือกใช้):** `แค่พิมพ์บอก ที่เหลือ 2day ทำ` · `ERP ที่ไม่ต้องเรียน` · `ทุกแผนก ข้อมูลชุดเดียว AI ตัวเดียว`

**จุดขายแกนหลัก 5 ข้อ** (ใช้ซ้ำทั้งหน้า):
1. **ง่ายแบบพิมพ์บอก** — ออกเอกสาร ค้นข้อมูล อนุมัติงาน ด้วยภาษาไทยธรรมดา
2. **ครบทุกแผนก ข้อมูลไหลต่อกัน** — ใบเสนอราคา → โปรเจกต์ → จัดซื้อ → ใบแจ้งหนี้ ไม่ต้องกรอกซ้ำ
3. **ถูกกฎหมายไทย** — VAT, หัก ณ ที่จ่าย, ประกันสังคม, ภาษีเงินได้ อัปเดตตามกฎหมาย
4. **AI ที่ข้อมูลไม่ออกนอกบ้าน** — ปลอดภัยสำหรับข้อมูลลูกค้า ราคาทุน และเงินเดือน
5. **เริ่มแผนกเดียวได้** — เปิดแอปเพิ่มเมื่อพร้อม ข้อมูลชุดเดิม

<a id="c2"></a>
## C2. โครงหน้า 2day แบบ section ต่อ section (ร่าง copy ใหม่)

> ตัวเลขใน `[ ]` คือ placeholder ต้องใส่ค่าที่ 2day ทำได้จริงเท่านั้น
> **ตัวละครหลักทั้งหน้า (สมมติ):** บริษัท **"เย็นฉ่ำ เอ็นจิเนียริ่ง"** รับติดตั้งและซ่อมระบบแอร์ พนักงาน 64 คน 2 สาขา · ลูกค้าตัวอย่าง **"โรงแรมริมน้ำ"** · ฝ่ายขาย **"พี่ต่อ"** · จัดซื้อ **"พี่นก"** · HR **"พี่แอน"** · ช่าง **"บีม"**
> เลือกธุรกิจนี้เพราะงานเดียวแตะครบทุกแผนก (เสนอราคา → ซื้อของ → จัดช่าง → คุมโปรเจกต์ → วางบิล) ถ้ากลุ่มเป้าหมายหลักต่างไป ให้เปลี่ยนตัวละครแต่คงโครงเรื่องไว้

### 0) Nav
- ซ้าย (แคปซูลดำ): โลโก้ 2day · **แอป ▾** · สำหรับธุรกิจ ▾ · ราคา · บทความ
- เมนู **แอป ▾** เป็น mega menu แบ่ง 5 กลุ่มตามแผนก แต่ละกลุ่มมีสีพาสเทลประจำ (ใช้สีเดียวกันทั้งหน้า):

| กลุ่ม | สี | แอป/โมดูล |
|---|---|---|
| ขาย | ฟ้า | ใบเสนอราคา · ใบแจ้งหนี้/วางบิล · ใบกำกับภาษี/ใบเสร็จ · ลูกค้า (CRM) |
| ซื้อ | ส้ม | ขอซื้อ (PR) · สั่งซื้อ (PO) · สั่งจ้าง · ผู้ขาย · รับของ · คลัง |
| คน | ม่วง | พนักงาน · ลงเวลา · ลา/OT · เงินเดือน · ประเมินผล |
| งาน | เขียว | โปรเจกต์ · งาน/บอร์ด · Timesheet · ต้นทุนโครงการ |
| เงิน | เหลือง | ค่าใช้จ่าย · ภาษีซื้อขาย · หัก ณ ที่จ่าย · รายงานการเงิน |

- ขวา: TH/EN · เข้าสู่ระบบ · **CTA เดียวทั้งหน้า: "ลองพิมพ์สั่ง 2day"** (ขอบรุ้งหมุน B2)

### 1) Hero — AI command bar ที่ "ลองได้จริง"
- Eyebrow: `AI ERP สำหรับธุรกิจไทย`
- **H1 (B1):** `งานวันนี้ จบวันนี้`
- **กล่องคำสั่ง AI** (B2 + B3) — placeholder วนตัวอย่าง **ข้ามแผนก** เพื่อสื่อว่าครบทุกงาน:
  - `ออกใบเสนอราคาให้โรงแรมริมน้ำ แอร์ 18,000 BTU 12 เครื่อง พร้อมติดตั้ง ลด 5%…`
  - `เปิดใบขอซื้อท่อทองแดง 200 เมตร เทียบราคาจาก 3 ร้านที่เคยซื้อ…`
  - `บีมขอลาป่วยพรุ่งนี้ หาช่างแทนงานโรงแรมริมน้ำให้หน่อย…`
  - `โปรเจกต์ไหนเกินงบหรือเลยกำหนดบ้างเดือนนี้…`
  - `ใบแจ้งหนี้ไหนค้างเกิน 30 วัน ร่างข้อความทวงให้ด้วย…`
- **ชิปแผนกใต้กล่อง:** `ใบเสนอราคา` `จัดซื้อ` `HR` `โปรเจกต์` `บัญชี` — กดแล้ว **เล่น mini demo ของแผนกนั้นในกล่องเดิม** (ดู D3-P4) = ผู้ชมลองได้ทันทีโดยไม่ต้องสมัคร
- กดส่งข้อความเอง → AI ตอบแบบ demo (ใช้ชุดคำตอบที่เตรียมไว้ หรือ AI จริงบนข้อมูลตัวอย่าง) แล้วปิดท้ายด้วย `อยากเห็นกับข้อมูลบริษัทคุณ? ทดลองฟรี [x] วัน`
- Sub-headline ใต้กล่อง: `ขาย จัดซื้อ HR บัญชี และโปรเจกต์ ครบในระบบเดียว ใช้งานด้วยการพิมพ์บอก ถูกกฎหมายไทย ข้อมูลไม่ออกนอกบริษัท`
- **ฐาน hero:** เปลี่ยนจากกำแพงรูปถ่าย เป็น **"กำแพงมือถือ"** — จอมือถือโค้งเรียงกัน แต่ละจอเล่นคลิป use case สั้น ๆ (D3-P6) = บอกว่า "ทำได้หลายอย่าง และใช้บนมือถือได้" โดยไม่ต้องพูด

### 2) Story Demo — "งานเดียว ไหลผ่านทุกแผนก" (B7 + B8 + B9 + B10)
- **ประโยคโจทย์** (เข้มขึ้นตามการเลื่อน):
  `"โรงแรมริมน้ำทักไลน์มาขอราคาติดตั้งแอร์ 12 ห้อง ทุกวันนี้ต้องทำใบเสนอราคาใน Excel สั่งของทางโทรศัพท์ จัดช่างในกลุ่มไลน์ แล้วค่อยมานั่งทำบิลตอนจบงาน"`
- ซูมเข้าหน้าจอ 2day → หัวเรื่อง: `พิมพ์บอกครั้งเดียว ทุกแผนกได้งานต่อทันที`
- พิมพ์ลงกล่อง AI → ไฮไลต์คีย์เวิร์ด **โรงแรมริมน้ำ · 12 ห้อง · ใบเสนอราคา · สั่งของ · ช่าง · บิล** → `เข้าใจแล้ว · แตกเป็น 4 งาน`
- **การ์ดงาน 4 ใบ สีตามแผนก** แต่ละใบมีหน้าต่างเด้ง "คลิกเอง" แล้วหดกลับเป็น thumbnail:
  1. **ขาย · ใบเสนอราคา QT-2569-0142** — AI ดึงข้อมูลลูกค้า + ราคาสินค้า + ค่าติดตั้งมาเติม (D3-P2) → ยอดนับขึ้น → VAT 7% → `ส่งทาง LINE` → สถานะ `ลูกค้าอนุมัติแล้ว ✓`
  2. **งาน · เปิดโปรเจกต์** — สร้างจากใบเสนอราคาอัตโนมัติ, แตกงาน (สำรวจหน้างาน → ติดตั้ง → ทดสอบ → ส่งมอบ), กำหนดวัน, งบตั้งต้นจากใบเสนอราคา
  3. **ซื้อ · PR → PO** — AI ตรวจคลัง (ท่อทองแดงขาด 140 ม.) → เปิด PR → เทียบราคา 3 ผู้ขาย → พี่นกกดอนุมัติบนมือถือ → PO ส่งผู้ขาย
  4. **คน · จัดช่าง** — เลือกช่าง 4 คนที่ว่างและมีทักษะ, บีมลาวันที่ 2 → AI เสนอคนแทน → ลงตาราง + Timesheet ผูกกับโปรเจกต์
- ตอนจบ: การ์ดที่ 5 เลื่อนเข้ามา **เงิน · ใบแจ้งหนี้** สร้างจากใบเสนอราคา + ต้นทุนจริงของโปรเจกต์โชว์ `กำไร [x]%`
- ปิดฉาก: `ไม่มีใครต้องกรอกข้อมูลเดิมซ้ำ` + ไดอะแกรมเส้นเชื่อม 5 แผนกที่ข้อมูล "วิ่ง" ผ่าน (D3-P2)

### 3) แผนกไหนก็ง่าย (B11) — tabs ตามแผนก
pattern ต่อ tab: **เสียงคนทำงาน → คำสั่งที่พิมพ์ → ผลลัพธ์ (mock UI) → ที่ได้ไป 3 ข้อ + ตัวจับเวลา "ใช้ไป x วินาที"**

| Tab | เสียงคนทำงาน (ร่าง) | พิมพ์บอก 2day | ผลลัพธ์ที่โชว์ |
|---|---|---|---|
| ขาย | "ทำใบเสนอราคาใบหนึ่ง 20 นาที เพราะต้องเปิดหาราคาเก่า" | `ใบเสนอราคาโรงแรมริมน้ำ แอร์ 12 เครื่อง ราคาเหมือนครั้งก่อน` | ใบเสนอราคาเต็มใบ + ปุ่มส่ง LINE/อีเมล/PDF |
| จัดซื้อ | "ขอซื้อของต้องเดินเอกสารให้เซ็น 3 คน" | `ขอซื้อโน้ตบุ๊ก 5 เครื่องให้ทีมขาย งบไม่เกิน 30,000 ต่อเครื่อง` | PR + สายอนุมัติ 3 ขั้น (กดผ่านทีละขั้นบนมือถือ) → PO |
| จัดจ้าง | "จ้างผู้รับเหมาย่อย ลืมหัก ณ ที่จ่ายบ่อย" | `ทำใบสั่งจ้างช่างไฟ สมชาย งานเดินสาย 45,000` | ใบสั่งจ้าง + หัก 3% อัตโนมัติ + 50 ทวิ พร้อมออก |
| HR | "พนักงานถามโควตาลาทั้งวัน" | (พนักงานพิมพ์ใน LINE) `เหลือลาพักร้อนกี่วัน` | แชท LINE ตอบทันที + ปุ่มยื่นลา |
| โปรเจกต์ | "รู้ว่างานไหนเกินงบ ก็ตอนจบงานไปแล้ว" | `โปรเจกต์ไหนเสี่ยงเกินงบ` | การ์ด 2 โปรเจกต์ + กราฟงบ vs จริง + ข้อเสนอแนะ |
| บัญชี | "สิ้นเดือนตามใบเสร็จค่าใช้จ่ายจากทุกคน" | (ถ่ายรูปใบเสร็จ) | อ่านใบเสร็จ → บันทึกค่าใช้จ่าย + ภาษีซื้อ |

ชิปท้าย (ธุรกิจ): `รับเหมา · ติดตั้ง/ซ่อม · ค้าส่ง · โรงงาน · เอเจนซี่ · ไอที · ร้านหลายสาขา · … · ธุรกิจไหนก็ตั้งค่าได้`

### 4) เริ่มยังไง — 3 ขั้น (ฆ่าความกลัว "ERP ติดตั้งนาน")
หัวเรื่อง: `เริ่มใช้ได้ใน [x วัน] ไม่ใช่ [x เดือน]`
1. **โยน Excel เดิมเข้ามา** — mini-UI: ลากไฟล์ 3 ไฟล์ → `ลูกค้า 412 · สินค้า 1,280 · พนักงาน 64 ✓`
2. **คุยกับ AI เพื่อตั้งค่า** — mini-UI: `เลขที่ใบเสนอราคาขึ้นต้น QT ปี พ.ศ.` → `ตั้งแล้ว` / `ซื้อเกิน 50,000 ให้ MD อนุมัติ` → `เพิ่มสายอนุมัติแล้ว`
3. **ใช้งานจริงวันแรก ทีมเราอยู่ข้าง ๆ** — mini-UI: เอกสารใบแรกออกจริง + ข้อความจากทีม onboarding
ใต้ 3 การ์ด: `เริ่ม [฿x]/ผู้ใช้/เดือน · ดูราคา ›`

### 5) AI ที่ลงมือทำงานข้ามแผนก (B13)
หัวเรื่อง: `ผู้ช่วยหนึ่งตัว รู้ทุกแผนกของบริษัทคุณ`
คำอธิบาย: `เพราะทุกแผนกอยู่ในระบบเดียว AI จึงทำงานต่อกันได้จริง ออกเอกสาร ค้นข้อมูล เสนอให้อนุมัติ และข้อมูลทั้งหมดไม่ออกนอกบริษัท`
6 ความสามารถ (ไอคอนสีตามแผนก): ออกเอกสารจากคำพูด · ถามตัวเลขธุรกิจ · เสนอให้กดอนุมัติ · ตามงานค้าง/บิลค้าง · ตอบพนักงานและลูกค้าทาง LINE · อ่านรูป/ไฟล์ (ใบเสร็จ, นามบัตร, ใบสั่งซื้อจากลูกค้า)
สคริปต์แชทวน (ข้ามแผนกในบทสนทนาเดียว):
- `สัปดาห์นี้ขายได้เท่าไหร่` → `[฿x] เพิ่ม 18% จากสัปดาห์ก่อน ส่วนใหญ่มาจากงานโรงแรม 2 งาน`
- `ของที่จะใช้งานโรงแรมริมน้ำมาครบยัง` → `ขาดท่อทองแดง 140 ม. PO-0381 ผู้ขายนัดส่งพรุ่งนี้ 10:00`
- `เลื่อนวันติดตั้งไปวันศุกร์ แล้วแจ้งลูกค้า` → **การ์ดเสนอ + ปุ่มอนุมัติ** → `เลื่อนแล้ว · แจ้งช่าง 4 คน และลูกค้าทาง LINE แล้ว`
แถบใต้สุด: `ทุกแพ็กเกจมีโควตา AI [x] ครั้ง/เดือน`

### 6) ใช้ยังไงในแต่ละวัน — กำแพงคลิปมือถือ (ใหม่ ดู D3-P5, P6)
หัวเรื่อง: `ทุกงานจบได้บนมือถือ`
- Carousel มือถือ 3D ตรงกลาง + แท็บแผนกด้านบน + คำอธิบายใต้จอที่ sync กับคลิป (คำสั่งที่พิมพ์ / ผลลัพธ์ / เวลาที่ใช้)
- ใต้ carousel: กำแพงคลิปเล็ก 2 แถววิ่งสวนทาง (ดูครบ 12–16 use case)

### 7) ครบในที่เดียว (B14)
หัวเรื่อง: `ทุกงานของบริษัท อยู่ในระบบเดียว`
กระเบื้อง ~36 ชิ้น **ระบายสีตามแผนก** (เห็นทันทีว่าครอบคลุม 5 แผนก): ใบเสนอราคา · ใบแจ้งหนี้ · ใบกำกับภาษี · ใบเสร็จ · ลูกค้า · PR · PO · สั่งจ้าง · ผู้ขาย · รับของ · สต็อก · หลายคลัง · พนักงาน · ลงเวลา · ลา · OT · เงินเดือน · ประกันสังคม · ประเมินผล · โปรเจกต์ · บอร์ดงาน · Timesheet · ต้นทุนโครงการ · ค่าใช้จ่าย · ภาษีซื้อขาย · หัก ณ ที่จ่าย · รายงาน · สายอนุมัติ · LINE · แอปมือถือ · สิทธิ์ผู้ใช้ · Audit log · หลายบริษัท · API · ผู้ช่วย AI · (เส้นประ) `ขั้นตอนเฉพาะ? ตั้งค่าได้`

### 8) เริ่มแผนกเดียว แล้วค่อยเปิดเพิ่ม (B15)
หัวเรื่อง: `เริ่มจากแผนกที่เจ็บที่สุด`
ย่อหน้า: `บางบริษัทเริ่มจากใบเสนอราคา บางที่เริ่มจากเงินเดือน เปิดแอปอื่นเพิ่มเมื่อพร้อม ลูกค้า สินค้า พนักงาน ยังเป็นข้อมูลชุดเดียว และ AI รู้จักทุกแอปที่เปิดทันที`
Stepper: `ขาย` → `+ จัดซื้อ` → `+ HR` → `+ โปรเจกต์` → `+ บัญชี` ; การ์ดขวาเพิ่มแอปทีละตัว พร้อมเส้นเชื่อมระหว่างแอปค่อย ๆ ลากขึ้น (SVG pathLength)
ท้ายการ์ดคงที่: `ลูกค้า 412 · สินค้า 1,280 · พนักงาน 64 · ข้อมูลชุดเดียว ✓`
ปิด section: `Built for 2day. Ready for tomorrow.`

### 9) เปรียบเทียบ (B16)
หัวเรื่อง: `ต่างกันที่วิธีทำงาน`
| | Excel + หลายโปรแกรม | ERP แบบเดิม | 2day |
|---|---|---|---|
| ออกเอกสาร | พิมพ์เอง copy ข้อมูลข้ามไฟล์ | กรอกฟอร์มหลายหน้า | พิมพ์บอก AI แล้วตรวจ |
| ข้อมูลข้ามแผนก | ส่งไฟล์ไปมา | เชื่อมกันแต่ต้องรู้เมนู | ไหลต่อกันเอง ถาม AI ได้ |
| เริ่มใช้ | ไม่ต้องติดตั้ง แต่ไม่มีระบบ | ติดตั้ง [หลายเดือน] + เทรน | [x วัน] + ทีมช่วย |
| ใช้บนมือถือ | แทบไม่ได้ | บางส่วน | ครบ + LINE |
| AI | — | เสริมแยก/ส่งข้อมูลออก | ในตัว ข้อมูลไม่ออกนอกบ้าน |

Race bar tabs (ใช้ตัวเลขที่จับเวลาจริง): `ออกใบเสนอราคา 1 ใบ` · `PR ถึง PO` · `ปิดเงินเดือน` · `เริ่มใช้ระบบ`
กล่อง "ง่าย แต่คุมได้" 4 ข้อ: สิทธิ์ตามบทบาท · สายอนุมัติตามวงเงิน · Audit log ทุกการแก้ · สำรองและ export ได้ทุกเมื่อ

### 10) ราคา
- ชื่อ section บอกตรรกะ: `จ่ายตามแอปที่เปิด และคนที่ใช้`
- Toggle รายเดือน/รายปี (ค่าเริ่มต้นรายปี), ขีดฆ่าราคารายเดือน, ป้าย `จ่าย 10 ได้ 12`
- **ตัวคำนวณ:** เลือกแอปด้วยชิป (ขาย/ซื้อ/คน/งาน/เงิน) + slider จำนวนผู้ใช้/พนักงาน → ราคารวมนับขึ้นลงแบบ count-up
- แพ็กเกจ (ร่างโครง): `Starter` (1–2 แอป) · `Business ⭐ ทั้งบริษัท` (ทุกแอป + AI เต็ม) · `Enterprise` (หลายบริษัท, API, ขั้นตอนเฉพาะ, ทีมดูแลใกล้ชิด)
- โครงการ์ดเหมือน woowey: เหมาะกับใคร → ราคา → ปุ่ม → `+ สิ่งที่เพิ่ม` → ได้อะไร → **ตัวอย่างคำสั่งที่พิมพ์ได้** (แทน "ตัวอย่างระบบ") → เวลาเริ่มใช้ / เวลาตอบกลับ

### 11) FAQ (ตอบขึ้นต้นด้วย "ได้/ไม่ต้อง/เป็นของคุณ")
1. 2day คืออะไร ต่างจาก ERP ทั่วไปยังไง
2. ราคาคิดยังไง เปิดแค่บางแอปได้ไหม
3. ต้องเทรนพนักงานนานไหม คนไม่ถนัดคอมใช้ได้ไหม
4. AI ออกเอกสารผิดได้ไหม ใครตรวจ (→ AI เสนอ คนกดยืนยัน ทุกเอกสารมีประวัติ)
5. AI เอาข้อมูลไปเทรนหรือส่งออกนอกไหม
6. ย้ายข้อมูลจาก Excel/โปรแกรมบัญชีเดิมได้ไหม ใช้กี่วัน
7. เอกสารถูกต้องตามสรรพากร (ใบกำกับภาษี, หัก ณ ที่จ่าย) ไหม
8. ส่งข้อมูลให้สำนักงานบัญชีภายนอกได้ไหม
9. เงินเดือน ประกันสังคม ภาษี อัปเดตตามกฎหมายไหม
10. ใช้บนมือถือ/ผ่าน LINE ได้แค่ไหน
11. ตั้งสายอนุมัติตามวงเงิน/แผนกได้ไหม
12. หลายบริษัทในเครือใช้ระบบเดียวได้ไหม
13. ข้อมูลเป็นของใคร export ได้ไหม (PDPA)
14. ทดลองใช้ฟรีได้ไหม มีสัญญาขั้นต่ำไหม

### 12) บทความ
หัวข้อที่คนค้นจริง: ใบเสนอราคาต้องมีอะไรบ้าง · ขั้นตอน PR/PO ที่เหมาะกับ SME · หัก ณ ที่จ่ายจ้างผู้รับเหมา · เลือก ERP สำหรับ SME ไทย · ใช้ AI ในงานเอกสารบริษัทให้ปลอดภัย · คุมต้นทุนโครงการไม่ให้เกินงบ

### 13) Final CTA + Footer
- ริบบิ้นคลื่น (B19) **ใช้การ์ดเอกสารจริงแทนรูปถ่าย** (ใบเสนอราคา, PO, สลิป, บอร์ดโปรเจกต์) ไหลเป็นคลื่น
- H2 ซ้ำ hero `งานวันนี้ จบวันนี้` + กล่องคำสั่ง AI อีกครั้ง (ให้ลองก่อนออกจากหน้า) + ปุ่ม CTA หลัก + "ดูราคา"
- 3 จุดเด่น: พิมพ์บอกแทนกรอกฟอร์ม · ครบทุกแผนก ข้อมูลชุดเดียว · ข้อมูลไม่ออกนอกบ้าน
- ตาราง "สถานะ": ระบบทำงานปกติ ● · ตอบกลับภายใน [x] · เริ่มใช้ภายใน [x วัน] · กฎหมายล่าสุดที่อัปเดต [วันที่] · ราคาเริ่ม [฿x]

<a id="c3"></a>
## C3. ลำดับการลงมือทำ

| ลำดับ | งาน | ผลต่อ conversion | ความยาก |
|---|---|---|---|
| 1 | เลือก 6–8 use case ที่ "ว้าวและทำได้จริงวันนี้" (ดู D2) + จับเวลาจริง | สูงสุด | ต่ำ |
| 2 | เขียน copy ทั้งหน้าตาม C2 | สูงสุด | ต่ำ |
| 3 | Design tokens + สีประจำแผนก 5 สี + ฟอนต์ | สูง | ต่ำ |
| 4 | Hero: H1 (B1) + กล่องคำสั่ง AI ขอบรุ้ง (B2, B3) + ชิปแผนกเล่น mini demo (D3-P4) | สูงมาก | กลาง |
| 5 | Component "คำสั่ง → เอกสาร" (D3-P1) + "AI ไปดึงข้อมูล" (D3-P2) — ใช้ซ้ำทั้ง hero, demo, tabs | สูงมาก | กลาง |
| 6 | อัดคลิปมือถือ 12–16 คลิป (D4) | สูง (ใช้ซ้ำใน social ได้) | กลาง |
| 7 | Carousel มือถือ + กำแพงคลิป (D3-P5, P6) | สูง | กลาง |
| 8 | Story demo ข้ามแผนก (B8–B10) | สูงมาก | สูง |
| 9 | Reveal, tabs, stepper, race bars (B11, B12, B15, B16) | กลาง | ต่ำ |
| 10 | ราคา + ตัวคำนวณ + FAQ | สูง | ต่ำ |
| 11 | ตกแต่ง 3D (B4, B14, B19) | ความประทับใจ | กลาง–สูง |
| 12 | Landing page ต่อแผนก (/sales, /procurement, /hr, /project, /finance) และต่ออุตสาหกรรม ใช้ template เดียว | SEO + conversion | ต่ำ |

<a id="c4"></a>
## C4. Checklist ก่อนขึ้นจริง

**เนื้อหา**
- [ ] ทุก use case ที่โชว์ **ทำได้จริงในระบบวันนี้** (ถ้ายังไม่ได้ ให้ติดป้าย "เร็ว ๆ นี้" ชัด ๆ)
- [ ] ทุกตัวเลข (วินาที, วัน, ราคา) มาจากการจับเวลาจริง
- [ ] ข้อมูลในเอกสารตัวอย่างเป็นข้อมูลสมมติทั้งหมด (ชื่อบริษัท เลขผู้เสียภาษี ที่อยู่) ไม่ใช่ของลูกค้าจริง
- [ ] เอกสารตัวอย่างมีองค์ประกอบครบตามรูปแบบที่ใช้จริง (VAT, หัก ณ ที่จ่าย) ให้ฝ่ายบัญชีตรวจ
- [ ] CTA ใช้คำเดียวกันทุกจุด
- [ ] ไม่มีข้อความ รูป โลโก้ หรือโค้ดจาก woowey
- [ ] คำกล่าวอ้างเรื่องกฎหมาย/PDPA/ความปลอดภัยข้อมูล ให้ที่ปรึกษากฎหมายตรวจ

**ประสิทธิภาพ**
- [ ] คลิปทั้งหมด lazy-load และเล่นเฉพาะตัวที่อยู่ในจอ (D4)
- [ ] Three.js / canvas โหลดแบบ dynamic import และหยุด render เมื่อไม่อยู่ในจอ
- [ ] Timeline demo หยุดเมื่อออกนอกจอ / แท็บถูกซ่อน
- [ ] LCP < 2.5s บนมือถือ (H1 ไม่รอ JS, คลิปแรกมี poster)

**มือถือ**
- [ ] Story demo บนมือถือเป็นการ์ดแนวตั้งเลื่อนทีละงาน
- [ ] Carousel มือถือเหลือ 1 จอ + ปัดซ้ายขวา
- [ ] ปุ่ม/ชิปแตะง่าย (≥ 44px)

**Accessibility**
- [ ] `prefers-reduced-motion`: ปิด animation, คลิปไม่ autoplay (แสดง poster + ปุ่มเล่น)
- [ ] คลิปมีคำบรรยายข้อความใต้จอ (คนดูโดยปิดเสียงเข้าใจได้)
- [ ] Mock UI ใส่ `aria-hidden` หรือคำบรรยายสั้น ๆ
- [ ] ข้อความเทาบนขาว contrast ≥ 4.5:1

**วัดผล**
- [ ] Event: พิมพ์ในกล่อง hero, กดชิปแผนกไหน, ส่งคำสั่ง, ดูคลิปไหนจนจบ, เลื่อนถึงราคา, ใช้ตัวคำนวณ, กด CTA
- [ ] A/B test หัวเรื่อง hero ("งานวันนี้ จบวันนี้" vs "ERP ที่แค่พิมพ์บอก")
- [ ] ดูว่า use case ไหนถูกกดมากสุด แล้วเลื่อนขึ้นมาเป็นตัวแรกของ placeholder และ carousel

---

<a id="d"></a>
# D. โชว์ AI Use Case ให้เห็นว่า "ง่าย" + คลิปจากมือถือ

> หมวดนี้ไม่มีใน woowey แบบตรง ๆ แต่ต่อยอดจากหลักเดียวกัน (Show, don't tell) ให้เหมาะกับ ERP ที่ต้องพิสูจน์ความง่ายหลายแผนก

<a id="d1"></a>
## D1. หลักการโชว์ความง่าย

1. **คำสั่งต้องเห็นภายใน 1 วินาทีแรก** — คนดูต้องรู้ทันทีว่า "แค่พิมพ์แบบนี้"
2. **คำสั่งเป็นภาษาพูด มีคำผิดเล็ก ๆ หรือคำย่อได้** — "แอร์ 18000 btu 12 ตัว ลด 5%" ดูจริงกว่าประโยคสวยเป๊ะ และพิสูจน์ว่า AI เข้าใจภาษาคนทำงาน
3. **ผลลัพธ์ต้องเป็น "เอกสารจริงเต็มใบ"** ไม่ใช่แค่ข้อความตอบ — ใบเสนอราคาที่มีโลโก้ เลขที่ ยอดรวม VAT พร้อมส่ง
4. **โชว์ว่า AI ไปเอาข้อมูลมาจากไหน** — ราคามาจากรายการสินค้า, ที่อยู่มาจากข้อมูลลูกค้า, ส่วนลดจากประวัติ → คนดูเชื่อว่าถูกต้อง ไม่ได้มั่ว
5. **มีขั้น "คนตรวจแล้วกดยืนยัน" เสมอ** — ลดความกลัว AI ทำพลาด และสะท้อนการใช้งานจริง
6. **นับเวลาให้เห็น** — ชิป `⏱ 9 วินาที` มุมจอ เทียบกับ "แบบเดิม 20 นาที"
7. **นับคลิก** — `2 คลิก` สื่อความง่ายได้ชัดพอ ๆ กับเวลา
8. **หนึ่งคลิป หนึ่ง use case** — ยาว 6–12 วินาที จบที่ผลลัพธ์ค้าง 1 วินาที

<a id="d2"></a>
## D2. คลัง Use Case (เลือก 12–16 ตัวที่ทำได้จริง)

| # | แผนก | คำสั่งที่พิมพ์/ทำ (ภาษาพูด) | สิ่งที่ AI ทำ | ผลลัพธ์ที่โชว์ | รูปแบบที่เหมาะ |
|---|---|---|---|---|---|
| 1 | ขาย | `ใบเสนอราคาโรงแรมริมน้ำ แอร์ 18000 btu 12 ตัว พร้อมติดตั้ง ลด 5%` | ดึงลูกค้า ราคา ค่าติดตั้ง คำนวณ VAT | ใบเสนอราคาเต็มใบ + ส่ง LINE | เดสก์ท็อป P1+P2 / มือถือ |
| 2 | ขาย | `แปลงใบเสนอราคา 0142 เป็นใบแจ้งหนี้ มัดจำ 30%` | สร้างเอกสารต่อเนื่อง | ใบแจ้งหนี้มัดจำ | มือถือ |
| 3 | ขาย | (ถ่ายรูปนามบัตร) | อ่านรูป สร้างลูกค้าใหม่ | การ์ดลูกค้าพร้อมข้อมูล | มือถือ (กล้อง) |
| 4 | ขาย | `บิลไหนค้างเกิน 30 วัน ร่างข้อความทวงให้` | ค้นใบแจ้งหนี้ ร่างข้อความ | รายการ 3 บิล + ข้อความพร้อมส่ง | แชท |
| 5 | จัดซื้อ | `ขอซื้อท่อทองแดง 200 เมตร เทียบราคา 3 ร้าน` | เปิด PR ดึงประวัติราคาผู้ขาย | ตารางเทียบ + ไฮไลต์ถูกสุด | เดสก์ท็อป P2 |
| 6 | จัดซื้อ | (ปัดขวาอนุมัติ PR บนมือถือ) | ส่งต่อสายอนุมัติ → ออก PO | PO ส่งผู้ขาย | มือถือ P9 |
| 7 | จัดซื้อ | `ของจาก PO ไหนยังไม่ส่ง` | ตรวจสถานะรับของ | 2 PO ค้าง + วันนัด | แชท |
| 8 | จัดจ้าง | `ใบสั่งจ้างช่างไฟสมชาย เดินสาย 45,000` | สร้างใบสั่งจ้าง คำนวณหัก ณ ที่จ่าย | ใบสั่งจ้าง + 50 ทวิ | มือถือ |
| 9 | เงิน | (ถ่ายรูปใบเสร็จค่าน้ำมัน) | อ่านใบเสร็จ บันทึกค่าใช้จ่าย ภาษีซื้อ | รายการค่าใช้จ่ายรออนุมัติ | มือถือ (กล้อง) |
| 10 | เงิน | `สรุปเงินเข้าออกสัปดาห์นี้` | รวมข้อมูลจากขาย/ซื้อ/ค่าใช้จ่าย | การ์ดตัวเลข + กราฟเล็ก | แชท |
| 11 | HR | (พนักงานพิมพ์ใน LINE) `ลาป่วยพรุ่งนี้` | สร้างใบลา ส่งหัวหน้า | หัวหน้ากดอนุมัติใน LINE | LINE P7 |
| 12 | HR | `บีมลาวันศุกร์ หาช่างแทนงานโรงแรม` | ดูคนว่าง+ทักษะ เสนอคนแทน | การ์ดเสนอ + อนุมัติ | แชท |
| 13 | HR | `ปิดเงินเดือนรอบตุลาคม` | คำนวณ OT ประกันสังคม ภาษี | สรุปยอด + ส่งสลิป | เดสก์ท็อป |
| 14 | โปรเจกต์ | `เปิดโปรเจกต์จากใบเสนอราคา 0142` | แตกงาน ตั้งงบ มอบหมายคน | บอร์ดงาน 4 คอลัมน์ | เดสก์ท็อป |
| 15 | โปรเจกต์ | (ช่างพูดใส่มือถือ + ถ่ายรูปหน้างาน) `ติดตั้งห้อง 301–306 เสร็จแล้ว` | อัปเดตงาน แนบรูป คำนวณ % | progress ขยับ + แจ้ง PM | มือถือ (เสียง) |
| 16 | ผู้บริหาร | `โปรเจกต์ไหนเสี่ยงเกินงบ` | เทียบงบกับต้นทุนจริง | 2 โปรเจกต์ + เหตุผล | แชท |

**3 ตัวที่ควรเป็นพระเอก:** #1 ใบเสนอราคา (เข้าใจง่ายที่สุด ทุกธุรกิจมี) · #9 ถ่ายรูปใบเสร็จ (ว้าวบนมือถือ) · #11 ลาผ่าน LINE (ทุกคนในบริษัทใช้)

<a id="d3"></a>
## D3. Animation Patterns สำหรับโชว์ AI

### P1. คำสั่ง → เอกสารประกอบตัวเอง (Prompt-to-Document)
**ลำดับเวลา (~9 วินาที):**
1. 0.0s พิมพ์คำสั่งทีละตัว (40ms/ตัว)
2. 2.2s กดส่ง → คำสั่งย่อเป็นบับเบิลด้านบน
3. 2.6s AI "แยกความหมาย" เป็นชิปทีละอัน: `ลูกค้า: โรงแรมริมน้ำ` `สินค้า: แอร์ 18,000 BTU × 12` `บริการ: ติดตั้ง` `ส่วนลด: 5%`
4. 3.6s กระดาษเอกสารเลื่อนขึ้น หัวเอกสาร (โลโก้ เลขที่ QT-2569-0142 วันที่) จางเข้า
5. 4.2s แถวรายการเติมทีละแถว (ห่าง 150ms) ชิปจากข้อ 3 "บิน" เข้าไปเป็นค่าในช่อง (P2)
6. 5.4s ยอดรวม → ส่วนลด → VAT 7% → ยอดสุทธิ **นับขึ้น (count-up)** ทีละบรรทัด
7. 6.6s ตราประทับ/ลายเซ็นตกลงมาพร้อมเด้งเล็กน้อย
8. 7.0s ปุ่ม `ตรวจแล้ว ยืนยัน` ถูกกด → ปุ่ม `ส่งทาง LINE` `PDF` `อีเมล` โผล่
9. 7.8s ชิปมุมขวาบน `⏱ 7.8 วินาที · 2 คลิก`

```tsx
'use client'
import { motion, AnimatePresence, animate, useInView } from 'motion/react'
import { useEffect, useRef, useState } from 'react'

function CountUp({ to, run, delay = 0 }: { to: number; run: boolean; delay?: number }) {
  const [v, setV] = useState(0)
  useEffect(() => {
    if (!run) return
    const c = animate(0, to, { duration: 0.9, delay, ease: [0.22, 1, 0.36, 1], onUpdate: setV })
    return () => c.stop()
  }, [run, to, delay])
  return <>{v.toLocaleString('th-TH', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</>
}

const PROMPT = 'ใบเสนอราคาโรงแรมริมน้ำ แอร์ 18000 btu 12 ตัว พร้อมติดตั้ง ลด 5%'
const LINES = [
  { name: 'แอร์ติดผนัง Inverter 18,000 BTU', qty: 12, price: 21900 },
  { name: 'ค่าติดตั้งพร้อมอุปกรณ์มาตรฐาน', qty: 12, price: 3500 },
]

export function PromptToQuote() {
  const ref = useRef<HTMLDivElement>(null)
  const inView = useInView(ref, { amount: 0.5 })
  const [t, setT] = useState(0)          // เวลาที่ผ่านไป (วินาที)
  const [typed, setTyped] = useState(0)

  useEffect(() => {
    if (!inView) return
    setT(0); setTyped(0)
    const start = performance.now()
    let id = 0
    const loop = (now: number) => {
      const s = (now - start) / 1000
      setT(s); setTyped(Math.min(PROMPT.length, Math.floor(s / 0.04)))
      if (s < 12) id = requestAnimationFrame(loop)
      else { setT(0); setTyped(0); id = requestAnimationFrame(n => loop(n)) } // วนใหม่
    }
    id = requestAnimationFrame(loop)
    return () => cancelAnimationFrame(id)
  }, [inView])

  const subtotal = LINES.reduce((a, l) => a + l.qty * l.price, 0)
  const discount = subtotal * 0.05
  const vat = (subtotal - discount) * 0.07
  const show = (at: number) => t >= at

  return (
    <div ref={ref} className="relative mx-auto max-w-xl">
      {/* กล่องคำสั่ง */}
      <div className="glow-wrap"><div className="glow-border rounded-2xl p-4 text-sm">
        {PROMPT.slice(0, typed)}{typed < PROMPT.length && <span className="animate-pulse">|</span>}
      </div></div>

      {/* ชิปที่ AI แยกความหมาย */}
      <div className="mt-3 flex flex-wrap gap-2">
        {['ลูกค้า: โรงแรมริมน้ำ', 'สินค้า: แอร์ 18,000 BTU × 12', 'บริการ: ติดตั้ง', 'ส่วนลด: 5%'].map((c, i) =>
          show(2.6 + i * 0.25) && (
            <motion.span key={c} layoutId={`chip-${i}`} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }}
              className="rounded-full bg-sky-50 px-3 py-1 text-xs text-sky-700">{c}</motion.span>))}
      </div>

      {/* เอกสาร */}
      <AnimatePresence>{show(3.6) && (
        <motion.div initial={{ opacity: 0, y: 40 }} animate={{ opacity: 1, y: 0 }} transition={{ ease: [0.22, 1, 0.36, 1], duration: 0.6 }}
          className="mt-4 rounded-xl border bg-white p-6 shadow-xl">
          <div className="flex justify-between text-sm"><b>ใบเสนอราคา</b><span>QT-2569-0142</span></div>
          <p className="mt-1 text-xs text-neutral-500">ลูกค้า: โรงแรมริมน้ำ</p>
          <table className="mt-4 w-full text-sm"><tbody>
            {LINES.map((l, i) => show(4.2 + i * 0.15) && (
              <motion.tr key={l.name} initial={{ opacity: 0, x: -8 }} animate={{ opacity: 1, x: 0 }}>
                <td>{l.name}</td><td className="text-right">{l.qty}</td>
                <td className="text-right"><CountUp to={l.qty * l.price} run /></td>
              </motion.tr>))}
          </tbody></table>
          <div className="mt-4 space-y-1 text-right text-sm">
            {show(5.4) && <div>ส่วนลด 5% −<CountUp to={discount} run /></div>}
            {show(5.8) && <div>VAT 7% <CountUp to={vat} run /></div>}
            {show(6.2) && <div className="text-lg font-semibold">ยอดสุทธิ <CountUp to={subtotal - discount + vat} run /> บาท</div>}
          </div>
          {show(7) && <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="mt-4 flex gap-2">
            <button className="rounded-lg bg-neutral-950 px-3 py-1.5 text-sm text-white">ส่งทาง LINE</button>
            <button className="rounded-lg bg-neutral-100 px-3 py-1.5 text-sm">PDF</button>
          </motion.div>}
        </motion.div>)}
      </AnimatePresence>

      {show(7.8) && <motion.div initial={{ scale: 0.8, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}
        className="absolute -right-3 -top-3 rounded-full bg-lime-300 px-3 py-1 text-xs font-medium">⏱ 7.8 วินาที · 2 คลิก</motion.div>}
    </div>
  )
}
```
> ตัวเลขราคาในตัวอย่างเป็นค่าสมมติ ให้ใช้ราคาจากข้อมูล demo ของ 2day เอง

### P2. "AI ไปดึงข้อมูล" (Data fetch animation)
**เป้าหมาย:** ให้เห็นว่าข้อมูลในเอกสารไม่ได้มั่ว แต่มาจากแหล่งในระบบ
**ภาพ:** รอบเอกสารมีการ์ดแหล่งข้อมูลเล็ก ๆ ลอยอยู่ (สีตามแผนก): `ลูกค้า` `รายการสินค้า` `ประวัติราคา` `สต็อก` `ผู้ขาย` → เส้นโค้งลากจากการ์ดไปหาช่องในเอกสาร (เส้นค่อย ๆ วาด) → จุดแสงวิ่งตามเส้น → ช่องในเอกสารกระพริบไฮไลต์แล้วค่าปรากฏ → การ์ดแหล่งข้อมูลขึ้น ✓

**ทำ 2 แบบ เลือกตามความเหมาะ:**

(ก) **SVG เส้น + จุดแสงวิ่ง** — เหมาะกับไดอะแกรม
```tsx
<svg className="pointer-events-none absolute inset-0" viewBox="0 0 800 500">
  {sources.map((s, i) => (
    <g key={s.id}>
      <motion.path d={s.path} fill="none" stroke={s.color} strokeWidth={1.5} strokeDasharray="4 4"
        initial={{ pathLength: 0, opacity: 0 }} animate={run ? { pathLength: 1, opacity: 1 } : {}}
        transition={{ duration: 0.6, delay: i * 0.25 }} />
      <circle r={4} fill={s.color} className="data-dot" style={{ offsetPath: `path('${s.path}')`, animationDelay: `${i * 0.25 + 0.4}s` } as any} />
    </g>
  ))}
</svg>
```
```css
.data-dot { offset-distance: 0%; opacity: 0; animation: travel .7s ease-in-out forwards; }
@keyframes travel { 0% { offset-distance: 0%; opacity: 1; } 100% { offset-distance: 100%; opacity: 0; } }
```

(ข) **ชิปข้อมูล "บิน" จากการ์ดแหล่งเข้าช่องเอกสาร** — ใช้ `layoutId` ของ Motion: render ชิปไว้ในการ์ดแหล่งก่อน แล้วเมื่อถึงเวลา ให้ render ชิป `layoutId` เดียวกันในช่องเอกสารแทน Motion จะเลื่อนชิปข้ามจออัตโนมัติ
```tsx
{!filled ? <motion.span layoutId="price-18000" className="chip">21,900</motion.span>  /* อยู่ในการ์ด "รายการสินค้า" */
         : null}
{/* ในเอกสาร */}
<td>{filled && <motion.span layoutId="price-18000" className="chip" transition={{ type: 'spring', stiffness: 260, damping: 26 }}>21,900</motion.span>}</td>
```

### P3. Before / After (แบบเดิม vs 2day)
- กล่องแบ่งครึ่งด้วยเส้นลากได้ (drag slider)
- ซ้าย "แบบเดิม": Excel เปิดหลายแท็บ, copy-paste, ตัวจับเวลาวิ่ง `00:18:42` (เล่นเร่งความเร็ว)
- ขวา "2day": คำสั่งบรรทัดเดียว → เอกสารเสร็จ `00:00:08`
- ผู้ใช้ลากเส้นเองได้ = มีส่วนร่วม
```tsx
const [x, setX] = useState(50)
<div className="relative aspect-video overflow-hidden rounded-2xl">
  <OldWay className="absolute inset-0" />
  <NewWay className="absolute inset-0" style={{ clipPath: `inset(0 0 0 ${x}%)` }} />
  <input type="range" min={0} max={100} value={x} onChange={e => setX(+e.target.value)}
    className="absolute inset-0 cursor-ew-resize opacity-0" aria-label="เลื่อนเปรียบเทียบ" />
  <div className="pointer-events-none absolute inset-y-0 w-0.5 bg-white shadow" style={{ left: `${x}%` }} />
</div>
```

### P4. ชิปแผนกบนกล่องคำสั่ง hero (เล่น demo ในที่เดิม)
- ใต้กล่องคำสั่งมีชิป 5 แผนก กดชิปไหน กล่องคำสั่ง **พิมพ์คำสั่งของแผนกนั้นเอง** แล้วพื้นที่ใต้กล่องเล่นผลลัพธ์ย่อส่วน (P1 แบบสั้น 4–5 วินาที)
- glow รุ้งรอบกล่องเปลี่ยนโทนเป็นสีแผนกชั่วคราว (เปลี่ยน `--brand-stops` ด้วย CSS variable)
- ถ้าผู้ใช้ไม่กดอะไร 8 วินาที ให้เล่นวนเองทีละแผนก (หยุดทันทีเมื่อผู้ใช้โฟกัสกล่องหรือกดชิป)
```tsx
const DEMOS = {
  sales:    { color: '#38bdf8', prompt: 'ใบเสนอราคาโรงแรมริมน้ำ แอร์ 12 ตัว ลด 5%', Result: MiniQuote },
  purchase: { color: '#fb923c', prompt: 'ขอซื้อท่อทองแดง 200 ม. เทียบ 3 ร้าน',       Result: MiniPR },
  hr:       { color: '#a78bfa', prompt: 'บีมลาวันศุกร์ หาช่างแทนให้หน่อย',             Result: MiniLeave },
  project:  { color: '#4ade80', prompt: 'โปรเจกต์ไหนเสี่ยงเกินงบ',                    Result: MiniRisk },
  finance:  { color: '#facc15', prompt: 'สรุปเงินเข้าออกสัปดาห์นี้',                   Result: MiniCash },
} as const
```

### P5. Carousel มือถือ 3D (คลิปจริงจากมือถือ)
- มือถือ 5 เครื่องเรียงโค้ง เครื่องกลางใหญ่ตรงหน้า เครื่องข้าง ๆ เล็กลง หมุนเอียง (`rotateY`) และจางลง
- **เล่นเฉพาะเครื่องกลาง** เครื่องอื่นหยุดที่ poster
- คลิปจบ → เลื่อนไปเครื่องถัดไปอัตโนมัติ
- ด้านบน: แถบความคืบหน้าแบ่งช่องแบบ Stories (หนึ่งช่องต่อคลิป)
- ด้านล่าง: คำบรรยาย sync กับคลิป — `คำสั่ง: …` → `ผลลัพธ์: …` → `⏱ x วินาที`
- ปัดซ้ายขวาได้ (มือถือ) / ลูกศร + คีย์บอร์ด (เดสก์ท็อป)

```tsx
'use client'
import { motion } from 'motion/react'
import { useEffect, useRef, useState } from 'react'

type Clip = { src: string; poster: string; dept: string; prompt: string; result: string; secs: number }

function Phone({ clip, active, onEnded }: { clip: Clip; active: boolean; onEnded: () => void }) {
  const v = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    const el = v.current; if (!el) return
    if (active) { el.currentTime = 0; el.play().catch(() => {}) } else el.pause()
  }, [active])
  return (
    <div className="relative aspect-[9/19.5] w-[240px] rounded-[42px] bg-neutral-950 p-[10px] shadow-2xl">
      <div className="absolute left-1/2 top-[14px] z-10 h-[22px] w-[80px] -translate-x-1/2 rounded-full bg-black" />
      <video ref={v} muted playsInline preload={active ? 'auto' : 'none'} poster={clip.poster} onEnded={onEnded}
        className="h-full w-full rounded-[32px] bg-white object-cover">
        <source src={clip.src.replace('.mp4', '.webm')} type="video/webm" />
        <source src={clip.src} type="video/mp4" />
      </video>
    </div>
  )
}

export function PhoneCarousel({ clips }: { clips: Clip[] }) {
  const [i, setI] = useState(0)
  const next = () => setI(p => (p + 1) % clips.length)
  return (
    <div className="relative">
      <div className="mx-auto mb-6 flex max-w-sm gap-1">
        {clips.map((_, k) => <div key={k} className={`h-1 flex-1 rounded ${k <= i ? 'bg-neutral-900' : 'bg-neutral-200'}`} />)}
      </div>
      <div className="relative h-[560px] [perspective:1400px]">
        {clips.map((c, k) => {
          let d = k - i; if (d > clips.length / 2) d -= clips.length; if (d < -clips.length / 2) d += clips.length
          if (Math.abs(d) > 2) return null
          return (
            <motion.div key={c.src} className="absolute left-1/2 top-0 -ml-[120px] cursor-pointer"
              animate={{ x: d * 230, rotateY: d * -28, scale: 1 - Math.abs(d) * 0.14, opacity: 1 - Math.abs(d) * 0.3, zIndex: 10 - Math.abs(d) }}
              transition={{ type: 'spring', stiffness: 180, damping: 26 }} onClick={() => setI(k)}>
              <Phone clip={c} active={d === 0} onEnded={next} />
            </motion.div>
          )
        })}
      </div>
      <motion.div key={i} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }} className="mt-6 text-center">
        <p className="text-xs text-neutral-500">{clips[i].dept}</p>
        <p className="mt-1 font-medium">“{clips[i].prompt}”</p>
        <p className="mt-1 text-sm text-neutral-600">{clips[i].result} · ⏱ {clips[i].secs} วินาที</p>
      </motion.div>
    </div>
  )
}
```

### P6. กำแพงคลิป (Use-case wall)
- 2 แถว มือถือเล็ก (~140px) วิ่งเป็น marquee สวนทางกัน ความเร็ว 40–60 วินาทีต่อรอบ
- คลิปในกำแพง **เล่นเฉพาะตอน hover** (เดสก์ท็อป) หรือแสดงเป็นภาพ GIF-like แบบ WebP animated ขนาดเล็ก เพื่อไม่ให้หน่วง
- คลิกจอไหน → เปิด lightbox เล่นคลิปเต็ม + คำบรรยาย
- hover แถวทั้งแถว → marquee หยุด (`animation-play-state: paused`)
```css
@keyframes marquee { to { transform: translateX(-50%); } }
.wall-row { display: flex; gap: 16px; width: max-content; animation: marquee 50s linear infinite; }
.wall-row.reverse { animation-direction: reverse; }
.wall-row:hover { animation-play-state: paused; }
```
(ทำซ้ำรายการคลิป 2 ชุดต่อกันใน `.wall-row` เพื่อให้วนไม่สะดุด)

### P7. แชท LINE จำลอง
- กรอบมือถือ + หน้าตาแชทแบบ LINE (ใช้สีและไอคอนของ 2day เอง ไม่ใช้โลโก้ LINE เกินกว่าการบอกว่ารองรับ)
- ลำดับ: พนักงานพิมพ์ `ลาป่วยพรุ่งนี้` → บอท 2day ตอบเป็นการ์ด (ประเภทลา, วันที่, โควตาคงเหลือ) + ปุ่ม `ยืนยัน` → อีกฝั่ง (หัวหน้า) ได้การ์ด `อนุมัติ / ไม่อนุมัติ` → กดอนุมัติ → พนักงานได้ข้อความยืนยัน
- เล่นแบบ split 2 มือถือข้างกัน (พนักงาน | หัวหน้า) = เห็นทั้งสองฝั่งพร้อมกัน

### P8. Command palette (⌘K)
- กด ⌘K (หรือโชว์ animation ปุ่มกด) → กล่องค้นหากลางจอ → พิมพ์ `po` → รายการแนะนำ: `สร้าง PO ใหม่` `PO ค้างรับของ (2)` `ถาม AI: PO ไหนเกินงบ` → เลือก → ไปหน้านั้นทันที
- สื่อว่า "ไม่ต้องจำเมนู ERP" ซึ่งเป็นความเจ็บปวดหลักของ ERP แบบเดิม

### P9. ปัดเพื่ออนุมัติ (มือถือ)
- การ์ดคำขอซ้อนกัน (PR, ใบลา, ค่าใช้จ่าย) ปัดขวา = อนุมัติ (พื้นเขียว ✓), ปัดซ้าย = ส่งกลับ
```tsx
<motion.div drag="x" dragConstraints={{ left: 0, right: 0 }} dragElastic={0.7}
  onDragEnd={(_, info) => { if (info.offset.x > 120) approve(); else if (info.offset.x < -120) reject() }}
  style={{ rotate: useTransform(x, [-200, 200], [-8, 8]) }} className="rounded-2xl bg-white p-4 shadow-lg">
  {/* PR-0381 · ท่อทองแดง 200 ม. · ฿[x] */}
</motion.div>
```
- ใน demo อัตโนมัติ ให้การ์ดถูก "ปัด" เองด้วย `animate={{ x: 400, rotate: 12, opacity: 0 }}` แล้วตัวนับ `รออนุมัติ 5 → 4` ลดลง

### P10. แผนภาพข้อมูลไหลข้ามแผนก
- 5 วงกลมแผนก (สีประจำ) เรียงเป็นวง เชื่อมด้วยเส้น
- เมื่อเลื่อนถึง: เอกสาร 1 ใบ (ไอคอนเล็ก) วิ่งตามเส้น ขาย → งาน → ซื้อ → คน → เงิน แต่ละจุดที่ผ่าน วงกลมสว่าง + ป้ายเล็ก (`ใบเสนอราคา` → `โปรเจกต์` → `PO` → `ตารางช่าง` → `ใบแจ้งหนี้`)
- ใช้เทคนิค P2(ก) ได้ทั้งหมด

<a id="d4"></a>
## D4. วิธีทำคลิปจากมือถือ (ตั้งแต่วางบทจนขึ้นเว็บ)

### 1) วางบทต่อคลิป (ใช้ template เดียวทุกคลิป)
| ช่วง | เวลา | สิ่งที่เห็น |
|---|---|---|
| เปิด | 0–1s | หน้าจอแอปพร้อมใช้ + กล่องคำสั่ง/ปุ่มที่จะกด |
| ทำ | 1–5s | พิมพ์คำสั่ง / ถ่ายรูป / พูด / ปัด |
| AI ทำงาน | 5–7s | สถานะ "กำลังทำ" + ข้อมูลเติมเข้า (ช่วงรอจริงให้เร่ง 2–4×) |
| ผลลัพธ์ | 7–10s | เอกสาร/การ์ดผลลัพธ์เต็มจอ |
| ค้าง | 10–11s | ค้างผลลัพธ์ 1 วินาที (ให้ตาอ่านทัน) |

### 2) เตรียมก่อนอัด
- **บัญชี demo แยก** ข้อมูลสมมติทั้งหมด (บริษัท เย็นฉ่ำ, ลูกค้า โรงแรมริมน้ำ ฯลฯ) ตรงกับตัวละครบนเว็บ ห้ามใช้ข้อมูลลูกค้าจริง
- ล้างการแจ้งเตือน (โหมดห้ามรบกวน), แบตเต็ม, สัญญาณเต็ม, ภาษาไทย, ขนาดตัวอักษรปกติ
- ธีมสว่าง (ให้เข้ากับเว็บ)
- Android: เปิด "แสดงการแตะ" ใน Developer options / iOS ไม่มีวงแตะ ให้ใส่วงแตะตอนตัดต่อ
- เขียนคำสั่งไว้ล่วงหน้า ซ้อมจนพิมพ์คล่อง (หรือใช้วิธีที่ 3 ด้านล่างให้พิมพ์อัตโนมัติ)

### 3) วิธีอัด 3 แบบ
| วิธี | เหมาะกับ | ข้อดี | ข้อเสีย |
|---|---|---|---|
| **(ก) อัดหน้าจอมือถือจริง** (iOS Screen Recording / Android Screen recorder) | กล้อง, เสียง, LINE, ปัด | ดูจริงที่สุด | ต้องอัดใหม่ทุกครั้งที่ UI เปลี่ยน |
| **(ข) อัดจากเบราว์เซอร์จำลองมือถือ** (DevTools device mode + โปรแกรมอัดจอ) | หน้าเว็บแอป | คุมขนาดจอได้ ภาพคม | ไม่มีกล้อง/LINE จริง |
| **(ค) อัดอัตโนมัติด้วยสคริปต์** (Playwright) | คลิปที่ต้องอัปเดตบ่อย | กดรันใหม่ได้ทุกครั้งที่ UI เปลี่ยน, จังหวะเท่ากันทุกคลิป | ตั้งค่าครั้งแรกนาน, คุณภาพวิดีโอที่บันทึกได้ต่ำกว่าอัดจอจริง |

**ตัวอย่างวิธี (ค):**
```ts
// scripts/record-quote.ts  — รัน: npx tsx scripts/record-quote.ts
import { chromium, devices } from 'playwright'

const browser = await chromium.launch()
const ctx = await browser.newContext({
  ...devices['iPhone 14'],
  locale: 'th-TH',
  recordVideo: { dir: 'clips/raw', size: { width: 390, height: 844 } },
})
const page = await ctx.newPage()
await page.goto('https://demo.2day.example/m/ai')            // ← URL บัญชี demo ของคุณ
await page.waitForTimeout(800)
await page.getByPlaceholder('พิมพ์บอก 2day').pressSequentially(
  'ใบเสนอราคาโรงแรมริมน้ำ แอร์ 18000 btu 12 ตัว พร้อมติดตั้ง ลด 5%', { delay: 55 })
await page.keyboard.press('Enter')
await page.getByText('ส่งทาง LINE').waitFor({ timeout: 20000 })
await page.waitForTimeout(1200)                               // ค้างผลลัพธ์
await ctx.close(); await browser.close()                      // ไฟล์ .webm จะอยู่ใน clips/raw
```

### 4) ตัดต่อ (CapCut / Premiere / DaVinci ก็ได้)
- ตัดหัวท้ายให้เหลือ 6–12 วินาที
- **เร่งเฉพาะช่วงรอ** 2–4× (ห้ามเร่งช่วงพิมพ์จนอ่านไม่ทัน)
- **ซูมเข้าจุดสำคัญ** (ยอดสุทธิ, ปุ่มอนุมัติ) 110–130% แล้วซูมกลับ
- ใส่วงแตะ (iOS)
- **ไม่ต้องใส่ข้อความบนคลิปสำหรับเว็บ** (เว็บมีคำบรรยายใต้จออยู่แล้ว) แต่ทำอีกเวอร์ชันที่มีข้อความไทยตัวใหญ่ไว้ลง TikTok/Reels
- ไม่ต้องมีเสียง (เว็บเล่นแบบปิดเสียงเสมอ)

### 5) Export สำหรับเว็บ
- ขนาด: กว้าง 720px (สูงตามสัดส่วนจอ), 30fps, ไม่มีเสียง
- เป้าหมาย: **≤ 1.5MB ต่อคลิป** (10 วินาที)
- ทำ 2 ไฟล์: MP4 (H.264, เล่นได้ทุกเครื่อง) + WebM (VP9, เล็กกว่า) + ภาพ poster
```bash
# MP4 (H.264) — ใส่ faststart ให้เริ่มเล่นได้ก่อนโหลดครบ
ffmpeg -i edited.mov -vf "scale=720:-2,fps=30" -an \
  -c:v libx264 -preset medium -crf 26 -pix_fmt yuv420p -movflags +faststart quote.mp4

# WebM (VP9)
ffmpeg -i edited.mov -vf "scale=720:-2,fps=30" -an \
  -c:v libvpx-vp9 -crf 34 -b:v 0 -row-mt 1 quote.webm

# Poster = เฟรมผลลัพธ์ (ก่อนจบ 1 วินาที) ให้คนเห็นผลลัพธ์แม้คลิปยังไม่เล่น
ffmpeg -sseof -1 -i quote.mp4 -frames:v 1 -q:v 3 quote-poster.jpg
```
> ถ้าไฟล์ยังใหญ่เกิน ให้เพิ่มค่า `-crf` ทีละ 2 (ภาพจะเบลอขึ้นเล็กน้อย)

### 6) ฝังในเว็บ
- `<video muted playsinline loop? preload="none" poster="...">` — `muted` + `playsinline` จำเป็นเพื่อให้ iPhone เล่นอัตโนมัติได้
- เล่นเมื่ออยู่ในจอ หยุดเมื่อออก (IntersectionObserver หรือ `useInView`)
- `prefers-reduced-motion`: ไม่ autoplay แสดง poster + ปุ่ม ▶
- เก็บไฟล์บน CDN, ตั้ง cache นาน, ตั้งชื่อไฟล์มีเวอร์ชัน (`quote.v3.mp4`) เพื่ออัปเดตได้โดยไม่ติด cache
```tsx
'use client'
import { useEffect, useRef } from 'react'
export function AutoClip({ src, poster, label }: { src: string; poster: string; label: string }) {
  const v = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    const el = v.current; if (!el) return
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const io = new IntersectionObserver(([e]) => e.isIntersecting ? el.play().catch(() => {}) : el.pause(), { threshold: 0.5 })
    io.observe(el); return () => io.disconnect()
  }, [])
  return (
    <video ref={v} muted playsInline loop preload="none" poster={poster} aria-label={label}>
      <source src={src.replace('.mp4', '.webm')} type="video/webm" />
      <source src={src} type="video/mp4" />
    </video>
  )
}
```

### 7) ใช้คลิปชุดเดียวหลายที่
| ที่ใช้ | เวอร์ชันคลิป |
|---|---|
| Hero (กำแพงมือถือ) | ไม่มีข้อความ, 720px, เล่นเมื่ออยู่ในจอ |
| Section "ใช้ยังไงในแต่ละวัน" (P5, P6) | ไม่มีข้อความ + คำบรรยายใต้จอ |
| Landing page ต่อแผนก | เฉพาะคลิปของแผนกนั้น |
| TikTok / Reels / Facebook | 9:16 เต็มจอ มีข้อความไทยตัวใหญ่ + hook 1 วินาทีแรก ("ออกใบเสนอราคาใน 8 วินาที") |
| Sales deck / เดโมให้ลูกค้า | ต่อหลายคลิปเป็น 60–90 วินาที |

<a id="d5"></a>
## D5. วางของในหน้าไว้ตรงไหน (สรุป)

| ตำแหน่ง | ใช้ pattern |
|---|---|
| Hero | กล่องคำสั่ง AI (B2, B3) + ชิปแผนก (P4) + กำแพงมือถือโค้ง (B4 ใส่วิดีโอแทนรูป) |
| Story demo | P1 + P2 + P10 ในหน้าต่างที่ซูมเข้า (B8–B10) |
| แผนกไหนก็ง่าย | Tabs (B11) แต่ละ tab ใช้ P1 แบบย่อ + ชิป ⏱ |
| เริ่มยังไง | mini-UI 3 การ์ด |
| AI | แชทวน (B13) + การ์ดอนุมัติ |
| ใช้ยังไงในแต่ละวัน | P5 carousel + P6 กำแพงคลิป + P7 LINE + P9 ปัดอนุมัติ |
| ครบในที่เดียว | B14 กระเบื้องสีตามแผนก |
| เริ่มแผนกเดียว | B15 + เส้นเชื่อมแอป |
| เปรียบเทียบ | P3 Before/After + B16 race bars + P8 ⌘K |
| ราคา | ตัวคำนวณ + count-up |
| CTA ท้าย | B19 ริบบิ้นเอกสาร + กล่องคำสั่ง AI อีกครั้ง |

<a id="d6"></a>
## D6. วัดผลการโชว์ use case
- คลิปไหนถูกดูจนจบมากที่สุด → ย้ายขึ้นเป็นคลิปแรกของ carousel และ placeholder ตัวแรก
- ชิปแผนกไหนถูกกดมากที่สุด → บอกว่าลูกค้าเจ็บเรื่องไหน ใช้กำหนดว่าจะทำ landing page แผนกไหนก่อน
- คนที่พิมพ์คำสั่งเองใน hero → เก็บข้อความ (ไม่ระบุตัวตน) มาเป็นไอเดีย use case ใหม่และปรับ demo
- เทียบ conversion ระหว่างคนที่ดู demo จบ กับคนที่ไม่ดู