# Hallmark audit — `mockup/index.html` (OneGov)

> ตรวจด้วย `hallmark audit` (อ่านอย่างเดียว ไม่แก้ไฟล์) · อ้างอิง `references/verbs/audit.md`, `references/anti-patterns.md`, `references/slop-test.md`
> ตรวจทั้งโค้ด (760 บรรทัด) และภาพเรนเดอร์จริงจาก Chrome headless ที่ 1440 px, 1280×800 (fold) และ 375 px (ผ่าน iframe)

## Pre-flight

- ไม่มี `/* Hallmark · macrostructure … */` stamp และไม่มี `.hallmark/log.json` จึงไม่มี stamp-vs-page check
- `design.md` ที่ root เป็น playbook ของผลิตภัณฑ์อื่น (woowey/2day) **ไม่ได้ถือเป็น locked design system** จึงไม่ตรวจ design-system drift
- ไม่มี genre ประกาศไว้ ตรวจตาม genre ค่าเริ่มต้น (editorial) และระบุไว้ในข้อที่ผลเปลี่ยนตาม genre (เช่น pure white ที่ modern-minimal อนุญาต)
- ฟอนต์: IBM Plex Sans Thai ตระกูลเดียว (L10) · สี: hex ใน `:root` (L12–21) · ไม่มี motion library · vanilla HTML

## Pre-emit critique (6 แกน)

`P3 H3 E2 S4 R2 V1`. **Specificity** ดี: copy เจาะจงบริบทไทยจริง (ThaID, DLT Smart Queue, Traffy Fondue, 1111, 1567) และมีแหล่งที่มาของตัวเลข. **Restraint** และ **Variety** ต่ำ เพราะโครงหน้าและของตกแต่งเป็นชุดสำเร็จของ "AI SaaS landing" แทบทุกชิ้น. **Execution** ต่ำ เพราะหัวข้อหลักตัดคำไทยผิดบนมือถือ, focus ring contrast ไม่ผ่าน และ token ไม่เป็นระบบ

## Structural fingerprint — verdict: **FAIL (critical)**

ลำดับ section ใน DOM:
`notice bar → AI nav (sticky, blur) → centred hero (eyebrow + gradient H1 + AI prompt box + chips + 3 stats) → split demo (ข้อความซ้าย / fake browser ขวา) → split demo (ข้อความซ้าย / fake phone ขวา) → centred tabs → 3 equal cards "3 ขั้น" → comparison table "เทียบกันชัด ๆ" → 6 equal cards 3×2 → FAQ accordion → gradient CTA band → 4-column footer`

นี่คือโครง "AI SaaS template" แบบมาตรฐาน (centred hero → features → how-it-works 3 ขั้น → comparison → trust grid → FAQ → gradient CTA → footer) ใส่ส่วนเสริมยอดนิยมของปี 2024–25 ครบชุด ได้แก่ prompt box แบบ ChatGPT ที่มีแสงเรืองหมุน, chips ตัวอย่างคำถาม, typewriter placeholder และ demo แชตใน fake browser. ทุก section ใช้สูตรเดียวกัน (eyebrow สีเขียวเล็ก → H2 กลางจอ → lead → grid) ระยะ padding เท่ากันหมด และสอง split section ก็วางข้อความซ้าย/ภาพขวาเหมือนกัน คนที่เห็นเว็บ AI-generated มาเยอะจะจำรูปแบบนี้ได้ทันที แม้ copy จะดีก็ตาม

---

## Critical (ships as slop)

**C1 · Structural fingerprint: AI template** · Where: ทั้งหน้า, L296–L597
→ Fix: เลือก macrostructure ที่เข้ากับงานบริการประชาชน เช่น *Workbench* (ช่องถามเป็นเครื่องมือหลักชิดซ้าย และมีรายการบริการ/สถานะแบบ directory อยู่ข้าง ๆ) หรือ *Long Document / Conversational FAQ* (อ่านลงเป็นเอกสารราชการที่เป็นมิตร) แล้วตัด section "3 ขั้น" กับ "trust 6 cards" รวมเข้าเนื้อหาส่วนอื่น

**C2 · The gradient headline** · Where: L74 (`.hero h1 .hl` ใช้ `background-clip:text` ไล่ blue→teal), L300
→ Fix: ใช้สีทึบ `var(--navy)` และถ้าต้องการเน้นคำ ให้ใช้น้ำหนักฟอนต์หรือเส้นใต้ที่วาดเอง 2px

**C3 · Floating-orb / aurora glow รอบ prompt box** · Where: L80–L84 (`.composer-wrap::before` เป็น `conic-gradient` 4 สี + `blur(18px)` + `animation:spin 10s infinite` และขยายตอน `:focus-within`)
→ Fix: ตัดทิ้งทั้งหมด ใช้กรอบ hairline 1px กับ focus ring ที่ชัดเจนแทน แสงเรืองหมุนรอบช่องพิมพ์คือภาพจำของ "AI product" โดยตรง

**C4 · Hero centred-everything (gate 6)** · Where: L31/L299 (eyebrow `.center`), L73 (H1 `text-align:center`), L76 (`.sub` center), L95 (chips `justify-content:center`), L99 (stats center)
→ Fix: จัด hero ชิดซ้ายตาม grid ให้ H1 กับช่องถามอยู่คอลัมน์ซ้าย แล้ววางสิ่งที่ให้ข้อมูลจริง (เช่น รายการบริการยอดนิยมหรือช่องทางด่วน 1111/1300) ทางขวา

**C5 · The AI nav (gate 42)** · Where: L51–L66, L270–L292: wordmark ซ้าย + ลิงก์ 5 ตัว + ปุ่ม CTA ขวา, sticky, พื้นขาวโปร่ง blur, hairline ล่าง
→ Fix: ใช้รูปแบบที่บอกว่าเป็นบริการสาธารณะ เช่น N6 masthead สองชั้น (แถบบนสำหรับขนาดตัวอักษร/ภาษา/สายด่วน แถบล่างสำหรับหมวดบริการ) หรือ N13 ที่ช่องค้นหา/ถามอยู่ใน nav เอง

**C6 · The AI footer (gate 43)** · Where: L249–L254, L581–L597: 4 คอลัมน์ (แบรนด์ / บริการ / ช่องทางทางการ / ข้อกฎหมาย) + hairline + ตัวเล็กท้ายหน้า
→ Fix: ใช้ Ft4 Dense colophon หรือ Ft2 บรรทัดเดียว ที่รวมสายด่วนสำคัญ (1111 / 1567 / 1300), disclaimer ต้นแบบ และแหล่งข้อมูลไว้ในย่อหน้าเดียว

**C7 · The 3-column feature grid / icon-tile cards** · Where: L204–L211 + L498–L505 (`.three` 3 การ์ดเท่ากัน), L221–L226 + L533–L540 (`.trust` 6 การ์ด 3×2 แต่ละใบมี emoji → หัวข้อ → 2 บรรทัด)
→ Fix: เปลี่ยน "3 ขั้น" เป็นลำดับขั้นแนวตั้งที่มีเส้นเชื่อม (ใช้รูปแบบเดียวกับ timeline L171–L180 ที่ทำไว้ดีแล้ว). ส่วน trust ให้เป็นรายการข้อความหนาแน่นสองคอลัมน์ ไม่ต้องมีการ์ดและ icon

**C8 · หัวข้อหลักตัดกลางคำบนมือถือ** · Where: L77 + L606–L624 (JS แตก H1 เป็น grapheme ทีละ `<span class="drop">` แบบ `inline-block`). ที่ 375 px บรรทัดแรกแตกเป็น "ติดต่อราชการเรื่องไห / น"
→ Fix: เลิกแตกตัวอักษร (ถ้ายังอยากมี entrance ให้ fade ทั้งบรรทัดครั้งเดียว) และห่อวลีด้วย `<span style="white-space:nowrap">` ตามจุดตัดคำไทยที่ตั้งใจไว้

## Major (looks AI-generated)

**M1 · Re-drawn UI chrome (gate 47)** · Where: L134–L137 + L352 (fake browser มีจุดไฟจราจรสามสีและ URL pill `onegov.example/ask`), L165–L168 + L386 (fake phone มีกรอบดำ 10px และ notch)
→ Fix: ตัดกรอบทิ้ง แล้ววางเนื้อหา demo ใน `<figure>` ที่มี hairline พร้อม caption "ตัวอย่างหน้าจอ"

**M2 · Generic emoji as icon (gate 30)** · Where: chips L314–L319, ปุ่มเครื่องมือ L306–L308 (🎤📷📍), tabs L419–L424, task L360–L363, feature-list L379–L382, trust L534–L539, persona avatar L344 (👨🏻‍🔧), r-photo L389 (💡), ❤️ ใน tab
→ Fix: เลือก icon set เดียว (เช่น Lucide หรือ Phosphor ที่เส้นหนาเท่ากัน) หรือตัด icon ออกจาก chips และ trust แล้วนำด้วยตัวอักษร. emoji แสดงผลต่างกันในแต่ละ OS และดูไม่เป็นทางการสำหรับงานรัฐ

**M3 · One-font page (Inter-everywhere analog)** · Where: L10, L26: ใช้ IBM Plex Sans Thai ทั้ง display และ body
→ Fix: จับคู่ฟอนต์ display ที่มีบุคลิก (เช่น Anuphan, Noto Serif Thai หรือ Chakra Petch ที่น้ำหนักหนัก) กับ body ที่อ่านง่ายสำหรับผู้สูงอายุ (เช่น Sarabun หรือ IBM Plex Sans Thai Looped แบบมีหัว)

**M4 · Eyebrow on every section** · Where: L31 และการใช้ที่ L299, L341, L375, L415, L495, L512, L531, L547 (8 จุด)
→ Fix: ลบทั้งหมด ยกเว้นอย่างมาก 1 จุดที่เป็นลำดับจริง. `text-transform:uppercase` ใช้กับอักษรไทยไม่ได้ผลอยู่แล้ว

**M5 · Centred everything** · Where: L36 `.center` ใช้ซ้ำใน services L414, how L494, compare L512, trust L530, faq L547, final CTA L239
→ Fix: ให้ทุกหัว section ชิดซ้ายตามคอลัมน์เนื้อหา แล้วเลือกจัดกลางเฉพาะจุดที่ตั้งใจจริง (อย่างมาก 1 จุด)

**M6 · Gradient wash ทุกพื้นผิว** · Where: L55 logo, L109 avatar, L128 story bg, L152 progress bar, L169 r-photo, L191–L193 (6 panel พาสเทล รวม lavender `#f4f0ff`), L211 (การ์ด c1–c3), L239 CTA band navy→teal
→ Fix: ใช้สีพื้นทึบตาม token 2–3 ระดับ และใช้ accent จุดเดียว (เช่น navy) ส่วน teal เก็บไว้ใช้กับสถานะ "สำเร็จ/ทางการ" เท่านั้น

**M7 · Dot-grid hero background with radial mask** · Where: L69–L72
→ Fix: ตัดออก. พื้นหลังลายจุดที่จางด้วย radial mask เป็นค่าเริ่มต้นของ template v0/shadcn

**M8 · AI-intro animations** · Where: L77–L78 (ทุกตัวอักษรหล่นพร้อม blur), L627–L640 (typewriter placeholder ที่มี caret `|` ปลอม), L686–L719 (demo แชตพิมพ์เอง)
→ Fix: เก็บ demo ไว้อย่างเดียว (และให้เริ่มเมื่อผู้ใช้กดเล่น) ส่วน placeholder ให้เป็นข้อความคงที่. ผู้สูงอายุอ่าน placeholder ที่เปลี่ยนตลอดเวลาไม่ทัน

**M9 · Animate-on-scroll on everything** · Where: L258–L259 `.reveal` ใช้กับ split, การ์ด, ตาราง, trust ×6, CTA (L340, L351, L374, L385, L500–L504, L513, L534–L539, L561), L755–L757
→ Fix: ตัด `.reveal` ทั้งหมด ให้เนื้อหาแสดงทันที

**M10 · `transition: all`** · Where: L139 `.demo-msg`, L144 `.task`
→ Fix: ระบุ `transition: opacity …, transform …`

**M11 · Auto-rotating tabs ไม่หยุดเมื่อ focus (gate 18 / WCAG 2.2.2)** · Where: L736–L752: หยุดเฉพาะ `mouseenter`, ไม่หยุดเมื่อ keyboard focus หรือตอน screen reader กำลังอ่าน และ `mouseleave` สั่งให้หมุนต่อ
→ Fix: ไม่หมุนอัตโนมัติ (แนะนำ) หรืออย่างน้อยหยุดเมื่อ `focusin` และมีปุ่มหยุด

**M12 · Mid-render token improvisation (gate 48)** · Where: hex แบบ inline นอก token ที่ L28, L38–L39, L49, L52, L80–L82, L86, L88, L142, L165–L170, L191–L193, L211, L239–L247 และ `style=""` แบบ inline อีกจำนวนมาก (เช่น L345, L352, L355, L389–L398, L499–L504, L556, L566, L655–L683)
→ Fix: ยกทุกสีขึ้นเป็น token (`--color-paper`, `--color-ink`, `--color-accent`, `--color-status-*`) และย้าย inline style ไปเป็น class

**M13 · Focus ring contrast ไม่ผ่าน และช่องพิมพ์หลักไม่มี focus ring (gate 40)** · Where: L27 `outline:3px solid #f5b400` บนพื้นขาว อัตราส่วนประมาณ 1.8:1 (ต้อง ≥ 3:1). L87 textarea ตั้ง `outline:none` และอาศัยแสงเรือง blur ที่ L84 แทน
→ Fix: ใช้ ring สี navy หรือวงแหวนสองชั้น (ขาว + navy) และให้ textarea แสดง `:focus-visible` ring ของตัวเอง

**M14 · Navigation หายไปทั้งหมดที่ ≤ 1180 px** · Where: L64 (`.menu{display:none}`) และ L65 (ซ่อน CTA กับภาษา ≤ 640 px) โดยไม่มีเมนูสำรอง. บนแท็บเล็ต แล็ปท็อป 1024 px และมือถือ จึงเหลือแค่โลโก้กับปุ่มขนาดตัวอักษร
→ Fix: เพิ่มปุ่ม "เมนู" (มีข้อความกำกับ ไม่ใช้แค่ไอคอน hamburger) ที่เปิด sheet ได้ และอย่าซ่อนตัวเลือกภาษาบนมือถือ

**M15 · Demo แชตบีบจนอ่านไม่ได้บนมือถือ** · Where: L144 `.task{grid-template-columns:auto 1fr auto}` ที่ 375 px ทำให้หัวข้อแตกเป็น 3–4 บรรทัดสั้น ๆ ("อบรมต่อใบ / ขับขี่ออนไลน์") เพราะ badge สถานะกินพื้นที่คอลัมน์ขวา
→ Fix: ที่ ≤ 480 px ให้ badge ลงไปอยู่ใต้หัวข้อ (`grid-template-columns:auto minmax(0,1fr)`) และซ่อน `.where`/`small`

**M16 · ข้อมูลระบบที่แต่งขึ้น (gate 46, honest copy)** · Where: L570–L575 (`สถานะระบบ ● ปกติ` ของระบบที่ยังไม่มีอยู่จริง และ "ค่าใช้จ่าย ฟรี"), L405 ("คาดว่า 1–2 วัน")
→ Fix: ตัด status-box ทิ้ง หรือติดป้ายชัดเจนว่า "ตัวอย่าง". ตัวเลข 4,429 / 145 มีแหล่งอ้างอิงที่ L596 แล้ว จึงผ่าน

**M17 · Pure white base (gate 7)** · Where: L18 `--bg:#ffffff` รวมถึง `#fff` ใน component ส่วนใหญ่
→ Fix: ใช้พื้นกระดาษอมสีเล็กน้อย (เช่น off-white อมน้ำเงินหรืออมครีม). *หมายเหตุ: ถ้าตั้งใจใช้ genre modern-minimal ข้อนี้อนุญาต แต่ต้องเลือก genre นั้นอย่างตั้งใจ*

## Minor (small taste issues)

**m1 · Icon-tile feature list** · Where: L162 (กล่อง icon 40px สี teal ใน `.feature-list`) → Fix: ใช้ icon inline กับหัวข้อ หรือตัด icon ออก

**m2 · ทุก section padding เท่ากันและคั่นด้วยเส้นประแบบเดียวกัน (gate 9)** · Where: L35 → Fix: ปรับระยะให้ต่างกัน (section แน่นสำหรับ compare/FAQ, section โล่งสำหรับ demo) และเปลี่ยนตัวคั่นเป็นสีพื้นแทนเส้นประ

**m3 · ตัดคำไทยทิ้งคำเดี่ยวในหัวข้อ desktop** · Where: H2 L376 แสดงเป็น "…ส่งให้ถูกหน่วย / งาน" ที่ 1440 px → Fix: ห่อ "หน่วยงาน" และวลีสำคัญด้วย nowrap และใช้ `text-wrap: balance` กับ h2

**m4 · `overflow-x:hidden` ที่ body เท่านั้น (gate 34)** · Where: L66 → Fix: ใช้ `overflow-x: clip` ทั้ง `html` และ `body`

**m5 · Grid track ที่เป็น `1fr` ล้วน (gate 50)** · Where: L130, L157, L189 → Fix: เปลี่ยนเป็น `minmax(0,1fr)`

**m6 · Three periods แทน ellipsis** · Where: L304, L631 ("…ปัญหาที่อยากแจ้ง...") → Fix: ใช้ `…`

**m7 · Button glow shadow** · Where: L38 (shadow navy ฟุ้งใต้ปุ่ม), L86 → Fix: ใช้ปุ่มทึบที่ไม่มี glow และให้ hover เปลี่ยนสีอย่างเดียว

**m8 · Split section สองอันวางทิศทางเดียวกัน** · Where: L338–L370 และ L372–L410 (ข้อความซ้าย/ภาพขวา ทั้งคู่) → Fix: ถ้ายังคงใช้ split ให้สลับทิศ หรือเปลี่ยนส่วนแจ้งปัญหาเป็นแบบเต็มกว้าง

**m9 · ไม่มี Hallmark stamp (gate 20)** · Where: L12 → Fix: ใส่ stamp เมื่อ redesign เพื่อให้รอบถัดไปตรวจ diversification ได้

---

## สิ่งที่ทำได้ดีและควรเก็บไว้

- Copy เจาะจงบริบทไทยจริงและซื่อตรง: บอกตรง ๆ ว่า "ไม่ยื่นแทน ไม่ขอรหัสผ่าน", ป้ายสถานะ "ออนไลน์ได้ครบ / บางส่วน / ต้องไปสำนักงาน" (L428–L489) และ disclaimer ต้นแบบ (L268, L596)
- ตัวเลขมีแหล่งอ้างอิง (L596). ปุ่มปรับขนาดตัวอักษร, skip link, `aria-live`, `prefers-reduced-motion` (L261–L264) และ timeline สถานะ (L401–L406) เป็นของจริงที่มีประโยชน์
- ปัญหาจึงอยู่ที่ **ภาพรวมทางสายตาและโครงหน้า** ไม่ได้อยู่ที่เนื้อหา ถ้าลอกของตกแต่ง AI ออก (gradient text, glow หมุน, dot grid, emoji, fake chrome, reveal) และเปลี่ยน macrostructure หน้านี้จะดูเป็นงานออกแบบของหน่วยบริการประชาชนได้ทันที

## Summary

**Summary — 8 critical · 17 major · 9 minor**
**Verdict — ships as slop** (โครงหน้าและของตกแต่งเป็น AI template ชัดเจน แม้เนื้อหาจะดี)
