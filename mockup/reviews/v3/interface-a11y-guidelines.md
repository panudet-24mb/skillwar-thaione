# รีวิว OneGov v3: Interface + Accessibility (WCAG 2.2) + Web Interface Guidelines

รีวิวแบบอ่านอย่างเดียว ไม่ได้แก้ไฟล์ต้นฉบับ

## ขอบเขตและวิธีตรวจ

- **ไฟล์ที่ตรวจ**: `mockup/index.html` (663 บรรทัด, HTML/CSS/JS ล้วน ไม่มี framework) และ `mockup/tokens.css` (68 บรรทัด, โทเคนเขียนเป็น `oklch()`)
- **ทิศทางดีไซน์**: พาสเทลสดใสแนว woowey.ai พร้อมวงแหวนรุ้ง ถือเป็นการเลือกโดยตั้งใจ รายงานนี้ไม่ได้ตัดสินเรื่องรสนิยม มีแต่จุดที่วัดได้ว่าพัง
- **กลุ่มผู้ใช้**: ประชาชนไทยทุกกลุ่ม รวมผู้สูงอายุและผู้มีสายตาเลือนราง
- **เอกสาร convention ที่พบ**: `AGENTS.md` (เป็นเรื่อง workflow ของ AI-DLC ไม่มีกฎ UI) และคอมเมนต์ Hallmark ในหัวไฟล์ `index.html:16-20` กับ `tokens.css:1-3` ไม่พบ design-system doc
- **Skill ที่โหลดและใช้ครบ**: better-interface (ตัวคุมลำดับ) → better-accessibility → better-layout → better-writing → better-typography → better-colors → better-ui และ web-design-guidelines (ดึงกฎล่าสุดจาก `vercel-labs/web-interface-guidelines/command.md`)

### วิธีตรวจ

1. **คอนทราสต์**: แปลง OKLCH → sRGB เองด้วยสคริปต์ Python (`/tmp/rv/c.py`) ใช้เมทริกซ์ OKLab ของ Björn Ottosson, clip ค่าที่อยู่นอก gamut แล้วคำนวณ relative luminance ตาม WCAG ส่วนสีโปร่งใส composite ใน sRGB-encoded space แบบเดียวกับเบราว์เซอร์
2. **ภาพหน้าจอ**: Chrome headless ที่ 1440×6200 และกรอบ iframe 390px กับ 320px
3. **ทดสอบพฤติกรรม**: สคริปต์ CDP ด้วย Node (`/tmp/rv/cdp.mjs`, `/tmp/rv/cdp2.mjs`) กด Tab จริง 40 ครั้ง, ลองปุ่มลูกศรกับ Home/End ใน tablist, Enter/Escape ที่เมนู, คลิกการ์ดบริการ, ส่งฟอร์มเปล่า, จำลอง `prefers-reduced-motion: reduce`, วัด overflow ที่ 320/390/640px (640px เท่ากับ zoom 200% บนจอ 1280) คูณขนาดตัวอักษร 18px และ 21px

### ความครอบคลุม

| โดเมน | หลักฐานที่ตรวจ | ผล |
| --- | --- | --- |
| Accessibility | ลำดับ Tab จริง 40 จุด, roving tabindex, เมนู, Escape, live region ทั้ง 5 จุด, ลำดับหัวข้อ, ขนาดเป้าหมายทุก control, reduced motion | 6 ข้อ |
| Layout | overflow ที่ 320/390/640px × ตัวอักษร 18/21px, ภาพหน้าจอมือถือ | 2 ข้อ (รวมในตาราง) |
| Writing | สตริงทั้งหมดในไฟล์ (ไม่มีไฟล์ locale), ข้อความ error/hint/empty state, คำศัพท์ | 3 ข้อ |
| Typography | type scale, line-height, การตัดคำภาษาไทย, ฟอนต์ที่โหลดจริง | 2 ข้อ |
| Colors | ค่าคอนทราสต์ 90+ คู่ (ตารางด้านล่าง), gamut, การใช้โทเคนตามบทบาท | 2 ข้อ |
| UI polish | press scale, hover บนจอสัมผัส, รัศมีซ้อน, transition | 1 ข้อ (รวม) |

---

## ค่าคอนทราสต์ที่วัดได้ (OKLCH → sRGB)

### ค่า sRGB ของโทเคน

ค่าที่มี OOG คืออยู่นอก gamut sRGB และเบราว์เซอร์จะ clip ให้

| โทเคน | hex | หมายเหตุ |
|---|---|---|
| ink / dark | #111a2d | |
| ink-2 | #505869 | |
| rule | #dde1ea | |
| blue / focus | #2154d8 | |
| blue-2 | #0f3bb7 | |
| pastel-lilac | #f0eaff | OOG |
| pastel-pink | #ffe5f2 | OOG |
| pastel-mint | #d2f9ea | |
| pastel-lemon | #fbf8ca | |
| pastel-sky | #d8f4ff | OOG |
| pastel-peach | #ffe8d6 | OOG |
| tone-lilac | #6741b1 | |
| tone-pink | #a72a68 | |
| tone-mint | #00694f | OOG |
| tone-lemon | #6f5c00 | OOG |
| tone-sky | #00669b | OOG |
| tone-peach | #ab4400 | |
| ok / ok-bg | #0f6a31 / #d0f7d6 | |
| part / part-bg | #934f00 / #ffecc1 | ทั้งคู่ OOG |
| visit / visit-bg | #454d5e / #e4e8f0 | |
| glow 1–6 | #457cfd #a76ef8 #f072b3 #ffa44e #c3e151 #44d0c1 | g4 OOG |

### คู่ข้อความ: ผ่านทั้งหมด

ข้อความทุกคู่ผ่าน 1.4.3 AA ที่ 4.5:1

| คู่ | ค่า |
|---|---|
| ink บน paper | 16.86:1 |
| ink-2 บน paper | 6.93:1 |
| ink-2 บน surface (label, placeholder) | 7.12:1 |
| ink-2 บนพาสเทล lilac / pink / mint / lemon / sky / peach | 6.10 / 6.04 / 6.27 / 6.59 / 6.20 / 6.04 |
| tone-* บน pastel-* คู่ของตัวเอง (ไอคอนชิป, `.pill-tag` 14.8px) | lilac 6.04, pink 5.60, mint 5.86, lemon 6.03, sky 5.38, **peach 4.97 (ต่ำสุด แต่ยังผ่าน 4.5)** |
| on-dark บน blue (ปุ่มหลัก) / blue-2 (hover) | 6.15 / 8.72 |
| blue บน paper (ลิงก์) / บน pastel-sky (เลขขั้นตอน, ปุ่ม +) | 6.15 / 5.50 |
| rule บน dark (`.beat.us p`, `.final p.lead`, `.foot`) | 13.28 |
| rule บนการ์ด `.hot` (ขาว 7% บน dark) | 10.98 |
| ok บน ok-bg / part บน part-bg / visit บน visit-bg | 5.77 / 5.35 / 6.89 |
| ป้ายสถานะ `.tile .st` (พื้น surface วางบนการ์ดพาสเทล) | ok 6.65–6.69, part 6.14–6.18, visit 8.36–8.42 |
| danger บน paper (`.hint.err`) | 6.40 |
| ink บน highlight (ไฮไลต์ "บอกเรา") | 13.80 |

### ตัวอักษรขาวบนสีกราเดียนต์รุ้ง

ถ้าวางข้อความขาวบนกราเดียนต์จะ **ตกทุกสต็อป**: g1 3.66, g2 3.28, g3 2.62, g4 1.91, g5 1.44, g6 1.85 ส่วน ink บนทุกสต็อปผ่าน (4.60–11.71)

ตอนนี้ไม่มีข้อความวางบนกราเดียนต์เลย กราเดียนต์อยู่แค่ที่โลโก้ `.logo i`, อวาตาร์ `.av`, เส้น `.ring-line` และวงแหวน จึง **ไม่เป็น finding** แต่ควรเขียนกฎนี้ไว้ใน `tokens.css:34` ว่า "ห้ามวางข้อความขาวบน glow ถ้าจำเป็นให้ใช้ ink"

### ฉากหลังฟุตเตอร์ที่มีแสงเรือง

- glow แต่ละดวงที่วางบน dark ทำให้ rule เหลือ 6.09–7.21:1 ซึ่งผ่าน
- กรณีแย่สุดตามทฤษฎีคือ g1 กับ g5 ซ้อนกัน จะได้ 3.82:1
- สุ่มพิกเซลจริงจากภาพหน้าจอแล้ว พื้นที่สว่างสุดยังให้ 7.1:1 จึงถือว่าผ่าน

### Non-text (1.4.11, 3:1) และวงโฟกัส

| คู่ | ค่า | ผล |
|---|---|---|
| วงโฟกัส blue บน paper / pastel-sky / pastel-mint | 6.15 / 5.50 / 5.56 | ผ่าน |
| วงโฟกัส blue บน dark (เมื่อแถบนำทาง sticky ลอยอยู่บนส่วน `.beat.us` หรือฟุตเตอร์) | **2.74** | ตก |
| วงโฟกัส on-dark ในแคปซูลนำทางสีเข้ม | 16.86 | ผ่าน |
| วงโฟกัส blue บนขอบรุ้ง g1 / g2 / g3 | 1.68 / 1.87 / 2.35 | ตก (กรณีวงโฟกัสไปทับขอบรุ้ง) |
| **ขอบรุ้ง 2px ของช่องพิมพ์ บน surface** | g1 3.76, g2 3.37, g3 2.69, g4 1.96, g5 1.48, g6 1.90 | ตกครึ่งวง |
| **แสงเรืองตอนโฟกัส ช่องพิมพ์ (opacity .32→.55)** | สีก่อนเทียบหลัง 1.35 (g1), 1.09 (g5) | **ตก 2.4.7 / 1.4.11** |
| เส้นขอบ rule 1.5px ของปุ่ม ghost / ชิป / ปุ่ม extra / กลุ่ม `.fs` บน paper | 1.27 | ไม่บังคับ เพราะข้อความหรือไอคอนบอกตัวตนได้ (ไอคอน ink-2 6.93) แต่ affordance อ่อนสำหรับผู้สูงอายุ |
| พื้นป้าย `.st` สี surface บนการ์ดพาสเทล | 1.08–1.17 | ไม่บังคับ เพราะข้อความในป้ายผ่าน |

---

## Findings (เรียงตามความรุนแรง แล้วตามขอบเขตผลกระทบ)

| # | Severity | Domain | Location | Before | After | Why |
|---|---|---|---|---|---|---|
| 1 | HIGH | layout | `index.html:71-83`, `:315-322` | กลุ่มปุ่มขนาดตัวอักษร `.fs` ล้นจอ วัดได้ที่ 320px ตัวอักษร 18px: `.fs` อยู่ที่ [246,370] ปุ่ม "ปกติ" และ "ใหญ่" อยู่นอกจอทั้งหมด (html มี `overflow-x:clip` จึงเลื่อนไปดูไม่ได้) ที่ 390px ตัวอักษร 21px ปุ่ม "ใหญ่" ก็หลุดจอ คนที่เพิ่งกดขยายจึง **ไม่เห็นปุ่มสำหรับกดกลับ** | ที่บรรทัด 72 เปลี่ยนเป็น `@media (max-width:40rem){.nav{padding:0 var(--space-sm);flex-wrap:wrap;row-gap:var(--space-2xs)}.right{margin-inline-start:auto}}` แล้วปรับ `section[id]{scroll-margin-top:150px}` (บรรทัด 32) ให้รับความสูงแถบนำทางที่เพิ่มขึ้น อีกทางคือย้าย `.fs` เข้าไปในเมนูมือถือ | Trigger: control ถูกตัดที่ 320px (1.4.10) และเป็นเครื่องมือหลักของกลุ่มสายตาเลือนราง |
| 2 | HIGH | layout / typography | `index.html:28` `.nw`, `:371 :397 :445` (h2), `:43` `.btn{white-space:nowrap}` | ที่ 320px ตัวอักษร 21px บรรทัดหัวข้อที่ห้ามตัดคำล้นจอ: "ไม่ควรต้องเปิดห้าเว็บ" [21,336], "แต่คุณเป็นคนตัดสินใจ" [21,351], "โดยคุณยังคุมเอง" [63,322] ปุ่มในคำตอบ "เว็บกรมการขนส่งทางบก" [53,340] ก็ล้น ทั้งหมดถูก `overflow-x:clip` ตัดหาย | เพิ่ม `@media (max-width:40rem){h2 .nw{white-space:normal}.acts .btn{white-space:normal;text-align:center;max-width:100%;padding-block:var(--space-3xs)}}` และลด `--text-2xl` (tokens.css:52) เป็น `clamp(1.5rem,3.6vw,2.6rem)` | Trigger: ข้อความถูกตัดที่ 320px หรือเมื่อขยายตัวอักษร (1.4.4, 1.4.10) |
| 3 | HIGH | accessibility | `index.html:107` (`outline:none`), `:55-59` | ช่องพิมพ์ `textarea` ปิด outline ไว้ ตัวบอกโฟกัสที่เหลือคือขอบรุ้งหมุน (ขอบเดิม สีไม่เปลี่ยน) และแสงเรืองเบลอที่ opacity .32→.55 วัดความต่างก่อนกับหลังได้แค่ **1.09–1.35:1** ถ้าเปิด reduced motion การหมุนหายไป เหลือแค่แสงเรืองจาง ๆ (ทดสอบแล้ว: `animation-name: none`, opacity 0.55) | เพิ่มบรรทัดใหม่ `.composer:focus-within form{box-shadow:0 0 0 3px var(--color-focus)}` หรือใช้ `.composer:has(textarea:focus-visible)` (วงสีน้ำเงินบน surface 6.15:1) ยังคงขอบรุ้งไว้ได้ | Trigger: control ที่เข้าถึงด้วยคีย์บอร์ดไม่มีตัวบอกโฟกัสที่มองเห็น (2.4.7, 1.4.11) และนี่คือ control หลักของหน้า |
| 4 | HIGH | accessibility | `index.html:127` `.answer:empty{display:none}`, `:356` | `#answer` ทำงานเป็น live region แต่ซ่อนด้วย `display:none` ตอนว่าง (วัดได้ `display: none`) region จึงไม่อยู่ใน accessibility tree ก่อนเนื้อหาจะเข้ามา โปรแกรมอ่านจอหลายตัวจะไม่ประกาศอะไรเลย และถ้าประกาศได้ก็จะอ่านการ์ดทั้งใบรวม checkbox กับปุ่ม โฟกัสค้างอยู่ที่ช่องพิมพ์ ผู้ใช้ไม่รู้ว่าคำตอบมาแล้ว | ลบบรรทัด 127 (ใช้ `.answer:empty{margin:0}` แทน) ลบ `aria-live` ออกจาก `#answer` (356) แล้วให้ `#qHint` ซึ่งเป็น polite อยู่แล้วบอกสั้น ๆ ใน `ask()` บรรทัด 595 เช่น `hint.textContent='ได้คำตอบเรื่อง '+(a.t||'นี้')+' แล้ว อยู่ด้านล่าง'` | งานหลักของหน้าไม่ถูกประกาศให้ผู้ใช้โปรแกรมอ่านจอ (4.1.3) |
| 5 | HIGH | accessibility | `index.html:641` (rptSend), `:607` (data-remind `outerHTML`), `:609` (data-wrong `replaceWith`) | ปุ่มที่ถูกกดถูกลบออกจาก DOM ทดสอบแล้วโฟกัสหลุดไป `BODY` ข้อความ `role="status"` ถูกแทรกพร้อมข้อความในครั้งเดียว ซึ่งประกาศได้ไม่แน่นอน ผู้ใช้คีย์บอร์ดเด้งกลับไปต้นหน้า และไม่รู้ว่า "ส่งเรื่องแล้ว" | ให้ใส่ `tabindex="-1"` บนข้อความที่แทน แล้วเรียก `.focus()` เช่น 641: `const p=…; acts.replaceWith(p); p.tabIndex=-1; p.focus();` ทำแบบเดียวกันที่ 607 และ 609 หรือคงปุ่มไว้แล้วเปลี่ยนเป็น `aria-disabled="true"` พร้อมข้อความผลลัพธ์ข้าง ๆ ใน region ที่มีอยู่ก่อนแล้ว | 2.4.3 Focus Order, 4.1.3 Status Messages ผู้ใช้ไม่รู้ผลของการส่งเรื่องร้องเรียน (เป็นจุดที่ทำให้เข้าใจผิดได้) |
| 6 | MEDIUM | accessibility | `index.html:603` | กดการ์ดบริการด้วย Enter แล้วหน้าเลื่อนขึ้นบน (scrollY=23) แต่ **โฟกัสยังอยู่ที่การ์ด** (top=4198) คำตอบอยู่ที่ y=883 ซึ่งเลยขอบจอ 900px ไปพอดี กด Tab ต่อแล้วหน้ากระโดดกลับลงไป scrollY=3863 | ในบรรทัด 603 ให้เลื่อนไปที่ `box` แทน `#ask` แล้วโฟกัสหัวข้อคำตอบ: `const h=box.querySelector('h3'); h.tabIndex=-1; h.focus({preventScroll:true}); box.scrollIntoView({block:'start',behavior:…})` | 2.4.3 ผู้ใช้คีย์บอร์ดและผู้สูงอายุหลงตำแหน่ง |
| 7 | MEDIUM | accessibility / typography | `index.html:21`, `tokens.css:50`, `:502`, `:317-319` | `html{font-size:18px}` เป็น px ทำให้ **ไม่สนค่าตัวอักษรเริ่มต้นที่ผู้ใช้ตั้งในเบราว์เซอร์** (คนสายตาเลือนรางที่ตั้งไว้ 24px จะได้ 18px) ปุ่ม "ใหญ่" ขยายได้แค่ 21px (+17%) และค่าที่เลือกหายเมื่อโหลดหน้าใหม่ | tokens.css:50 `--fs-root:112.5%` ปุ่มเป็น `data-fs="100%"`, `"112.5%"`, `"137.5%"` (เพิ่มขั้น ~22px) บรรทัด 502 `setProperty('--fs-root', b.dataset.fs)` แล้วบันทึกค่าด้วย `localStorage.setItem('fs',…)` | 1.4.4 ทำได้แค่ผ่าน zoom และกลุ่มเป้าหมายหลักใช้ฟีเจอร์นี้ได้น้อย |
| 8 | MEDIUM | writing / accessibility | `index.html:623 :625 :630` และปุ่ม extra `:338-340` | ปุ่มในเดโมแชต "แก้ไข", "ดูขั้นตอน", "เตือนอีกครั้งพรุ่งนี้", "เตรียมเอกสารให้", "ไปที่ e-Filing" กดแล้วไม่มีอะไรเกิดขึ้นเลย ส่วนปุ่มไมค์ รูป ตำแหน่ง ดูเหมือนใช้ได้ แต่กดแล้วได้ข้อความว่าใช้ไม่ได้ | ภาพในเดโมให้เปลี่ยนเป็น `<span class="btn sm" aria-hidden="true">` (เป็นภาพตัวอย่าง ไม่ใช่ปุ่ม) หรือใส่ `inert` ที่ `#msgs` ส่วนปุ่ม extra ให้ใส่ `aria-disabled="true"` พร้อมป้ายเล็ก "เร็ว ๆ นี้" ที่มองเห็นได้ | ปุ่มที่ไม่ทำงานทำให้เข้าใจผิด และผู้สูงอายุจะคิดว่าเว็บเสีย |
| 9 | MEDIUM | typography / writing | `index.html:345`, `:334`, `:557`, lead `:329` | ตัดบรรทัดภาษาไทยกลางคำประสม (ดูภาพ 320px): "เลขบัตร / ประชาชน", "หน้าบ้าน / ดับ", "ใบรับรอง / แพทย์", "หมดเดือน / หน้า" | ใช้ `.nw` ที่มีอยู่แล้วครอบวลีสั้น เช่น 345 `ไม่ต้องใส่<span class="nw">เลขบัตรประชาชน</span>` 329 `<span class="nw">ไฟถนนหน้าบ้านดับ</span>` และใน `docs` render `<span class="nw">${d}</span>` สำหรับข้อความที่ยาวกว่า 1 บรรทัด ให้ใส่ `<wbr>` ตรงรอยต่อวลี **ห้าม** ใช้ `word-break:keep-all` กับภาษาไทย | อ่านลื่นขึ้น ผู้สูงอายุไม่สะดุดคำ |
| 10 | MEDIUM | colors | `index.html:166 :200 :256 :262 :264` | ใช้โทเคนเส้นขอบ `--color-rule` เป็น **สีข้อความ** บนพื้นเข้ม (ตอนนี้ได้ 13.28:1) ถ้าปรับเส้นขอบให้อ่อนลง ข้อความจะจางตามไปด้วย | tokens.css เพิ่ม `--color-on-dark-2: oklch(91% 0.012 265);` แล้วแทน `var(--color-rule)` ใน 5 จุดนี้ | หลักใช้โทเคนตามบทบาทเท่านั้น |
| 11 | MEDIUM | colors | `tokens.css:20-32, 40-41, 35` | 11 ค่าอยู่นอก gamut sRGB (pastel lilac/pink/sky/peach, tone mint/lemon/sky, part, part-bg, glow g4) ไม่มีค่า sRGB สำรอง ค่าที่วัดในรายงานนี้คือค่าที่ clip แล้ว บนจอ P3 สีจะต่างจากนี้ | ลด chroma ให้อยู่ใน sRGB (เช่น pastel-sky `oklch(95% 0.03 230)`, tone-sky `oklch(48% 0.11 235)`) หรือประกาศค่า sRGB ก่อน แล้วค่อยใส่ค่าสด ๆ ใน `@media (color-gamut:p3)` แล้ววัดซ้ำ | คอนทราสต์ไม่คงที่ข้ามจอ |
| 12 | LOW | accessibility | `index.html:26`, `:71` | แถบนำทาง sticky ลอยทับส่วนสีเข้ม (`.beat.us`, ฟุตเตอร์) วงโฟกัสน้ำเงินของ `.cta` และ `.fs` เหลือ 2.74:1 บน dark | `.right :focus-visible{outline-color:var(--color-focus);box-shadow:0 0 0 6px var(--color-paper)}` (เพิ่มวงขาวรอบนอก) | 1.4.11 เฉพาะตอนเลื่อนผ่านส่วนเข้ม |
| 13 | LOW | writing | `:478-481`, `:579 :583 :589` | เบอร์สายด่วน 1111/1567/1300/191 และเบอร์หน่วยงานเป็น `<b>` กดโทรไม่ได้ ชิปใช้คำว่า "พาสปอร์ต" แต่การ์ดใช้ "หนังสือเดินทาง" (`:353` กับ `:363`) และ "ไม่อยู่ในนี้? ถามได้เลย" (`:543`) ใส่ "?" ซึ่งปกติภาษาไทยไม่ใช้ | `<a class="mono" href="tel:1111">1111</a>` ชิปเป็น "ทำพาสปอร์ต (หนังสือเดินทาง)" และ "ไม่มีเรื่องที่หา ถามได้เลย" | ผู้สูงอายุบนมือถือโทรได้ทันที และใช้คำเรียกสิ่งเดียวกันคำเดียว |
| 14 | LOW | accessibility / layout | `:142`, `:107`, `:584`, `:484-485` | (ก) checkbox ตัวแรกหดเล็กลงเมื่อป้ายตัดสองบรรทัด (เห็นในภาพ 320px) (ข) textarea `rows=2` + `resize:none` ทำให้ข้อความบรรทัดที่ 3 จมอยู่ใต้แถบปุ่ม (ค) h3 ในการ์ดคำตอบอยู่ใต้ h1 โดยข้าม h2 (ง) ลิงก์ `target=_blank` ในฟุตเตอร์ไม่บอกว่าเปิดแท็บใหม่ | (ก) `.docs input{flex:none;…}` (ข) `.composer textarea{field-sizing:content;max-height:12rem}` (ค) เปลี่ยน `<h3>` ใน `render()` เป็น `<h2 class="h3-size">` (ง) เพิ่ม `<span class="sr">(เปิดแท็บใหม่)</span>` | polish ด้าน a11y |
| 15 | LOW | ui | `:45 :118-119 :222-223` | กดแล้วย่อเป็น 0.97 และ 0.98 (ต่างกันสองแบบ) hover ที่ยกการ์ดด้วย `translateY` ไม่ได้อยู่ใต้ `(hover:hover)` บนจอสัมผัสจึงค้างหลังแตะ ไม่มี `touch-action:manipulation` | ใช้ `scale(0.96)` ทุกที่ ครอบ `.chip:hover,.tile:hover,.btn:hover` ด้วย `@media (hover:hover){…}` และใส่ `button,a{touch-action:manipulation}` | ความสม่ำเสมอและสถานะค้างบนมือถือ |

ไม่มี finding ที่ถูกตัดทิ้งเพราะเกินจำนวน trigger HIGH ทั้งหมดอยู่ในตารางแล้ว

---

## Web Interface Guidelines (Vercel): ข้อที่ยังไม่ครอบในตารางด้านบน

```text
## mockup/index.html

index.html:334 - placeholder ควรลงท้าย "…": "เช่น ใบขับขี่จะหมดเดือนหน้า ต้องทำยังไง…"
index.html:334 - textarea ไม่มี name/autocomplete="off"
index.html:594 - error ช่องว่าง: ไม่ตั้ง aria-invalid="true" บน #q (ข้อความบอกทางแก้ดีแล้ว)
index.html:306 - logo href="#" ไม่พาไปไหน → href="#main" หรือ "/"
index.html:401 - สถานะแท็บไม่สะท้อนใน URL (ยอมรับได้สำหรับต้นแบบ)
index.html:21  - ไม่มี color-scheme: light บน :root
index.html:—   - ไม่ได้ตั้ง -webkit-tap-highlight-color
index.html:306,474 - แบรนด์ OneGov / ThaID / Traffy Fondue ควรมี translate="no"
index.html:214 - ตัวกรองที่เลือกอยู่บอกด้วยพื้นทึบอย่างเดียว ควรเพิ่มไอคอนเช็กหรือขีดเส้นใต้ (ระดับข้อแนะนำ เพราะความต่างความสว่างชัดอยู่แล้ว)
index.html:58  - วงแหวนหมุนไม่สิ้นสุดขณะโฟกัส (เกิดจากการกระทำของผู้ใช้ และหยุดใต้ reduced motion แล้ว) → ✓ ยอมรับได้
```

ข้อที่ผ่านแล้ว:

- transition ระบุ property ชัด ไม่มี `transition: all`
- มี `prefers-reduced-motion` แล้ว (บรรทัด 268-272 และ JS `reduce`)
- ใช้ `tabular-nums` กับตัวเลข
- `theme-color` ตรงกับพื้นหน้า
- มี skip link เป็นจุด Tab แรก
- มี `scroll-margin-top`
- ไม่บล็อก zoom
- ใช้ `<button>` กับ `<a>` ถูกต้อง ไม่มี div คลิกได้
- ไอคอนตกแต่งใช้ `aria-hidden`
- ข้อความ error บอกทางแก้

---

## Verification

### ผ่าน (วัดหรือทดสอบจริง)

- **ลำดับ Tab** (1440px): skip link → โลโก้ → ลิงก์ 4 ตัว → ปุ่ม ก ×3 → CTA → textarea → ไมค์/รูป/ตำแหน่ง → ส่ง → ชิป ×6 → tab ที่เลือกอยู่ (มีจุดเดียว) → tabpanel → radio → การ์ด เป็นลำดับตามตรรกะ ทุกจุดยกเว้น textarea มี outline 3px
- **Roving tabindex**: กด ArrowDown ที่ tb1 แล้วโฟกัสไป tb2, `aria-selected=true`, tabIndex เป็น `-1,0,-1,-1` และโค้ดรองรับ Home/End
- **เมนูมือถือ** (390px): Enter แล้ว `aria-expanded=true` กับ `display:flex` กด Tab ไปที่ "ทำไมต้อง OneGov" กด Escape แล้วปิดเมนู `aria-expanded=false` และโฟกัสกลับที่ `.menu-btn`
- **Reduced motion**: ขอบรุ้งได้ `animation-name: none` และ `.enter` ก็ `none` ส่วน `.msg` แสดงทันที (แต่ข้อ 3 ยังอยู่)
- **ขนาดเป้าหมาย**: ไม่มี control ไหนเล็กกว่า 24×24 (วัดทุก a/button/input/summary/textarea) ปุ่มเล็กสุดคือ `.fs` 40×40 และ `.btn.sm` สูง 38px
- **Zoom 200%** (640px CSS ที่ตัวอักษร 18px): ไม่มีอะไรล้น และที่ 390px/18px ก็ไม่ล้น
- **ลำดับหัวข้อ**: h1 → h2 ×6 → h3 (story) เป็นลำดับที่ถูก ยกเว้นข้อ 14ค
- **ฟอนต์ที่โหลด**: Anuphan 700, IBM Plex Sans Thai Looped 400–700, Plex Mono 500 ไม่มีน้ำหนักที่เบราว์เซอร์ต้องสังเคราะห์เอง
- **Sticky nav กับโฟกัส** (2.4.11): ลอง Shift+Tab ย้อนผ่านการ์ด จุดโฟกัสอยู่ที่ top=343 ไม่ถูกบัง (nav ลงมาถึง 119px)

### Not verified

- ยังไม่ได้ทดสอบกับโปรแกรมอ่านจอจริง (VoiceOver/NVDA) ข้อ 4–5 อิงจากพฤติกรรม DOM และ accessibility tree ที่ทราบกันอยู่แล้ว
- ยังไม่ได้ทดสอบ forced-colors mode และ RTL (หน้านี้เป็นภาษาไทยอย่างเดียว ไม่ต้องรองรับ RTL)
- คอนทราสต์บนจอ P3 ยังไม่ได้วัด (ดูข้อ 11)

## Verdict

**Block**: ยังมี HIGH 5 ข้อ (ข้อ 1–5) ทุกโดเมนตรวจครบ ไม่มีโดเมนไหนเป็น `Not reviewed`
