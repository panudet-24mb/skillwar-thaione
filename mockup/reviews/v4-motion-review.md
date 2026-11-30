# รีวิวระบบ motion v4 · OneGov mockup

**ขอบเขต:** `mockup/index.html` (CSS บรรทัด 275–392 และ JS บรรทัด 605–797) + `mockup/tokens.css` บรรทัด 63–79
**สกิลที่ใช้:** review-animations · transitions-polish (`transitions review` เท่านั้น) · improve-animations (โหมดอ่านอย่างเดียว ไม่เขียน plans/) · make-interfaces-feel-better
**กลุ่มผู้ใช้:** ประชาชนทั่วไป รวมผู้สูงอายุ เข้าเว็บด้วยมือถือรุ่นเก่าได้ด้วย
**สถานะ:** อ่านอย่างเดียว ไม่ได้แก้ซอร์ส

## คำตัดสิน: **Block** (ต้องแก้ก่อน)

ระบบโดยรวมคิดมาดี ใช้ token สม่ำเสมอ ปิด/เปิดเมนูไม่สมมาตรถูกต้อง (250/150) stagger ทุกจุดรวมไม่เกิน 300ms และไม่มี `transition: all` หรือ `scale(0)` เลย แต่มีบั๊กที่ทำให้ความรู้สึกพังและวัดผลได้จริง 2 จุด

1. **hover และ press ของชิปคำถามในฮีโร่ไม่ทำงานเลย** เพราะ `animation-fill-mode: both` ของ `rise` ค้าง `transform:none` ไว้ตลอด (animation ชนะ declaration ปกติใน cascade)
2. **composer ค้าง `filter: blur(0px)` ถาวร** ทำให้ composer กลายเป็น backdrop root และ `backdrop-filter: blur(8px)` ของฟอร์มไม่เบลอพื้นหลังฮีโร่อีกต่อไป

ทั้งสองข้อยืนยันด้วย headless Chrome แล้ว (ดูหัวข้อการตรวจสอบ)

---

## Part 1 — ตารางข้อค้นพบ

| # | ระดับ | ตำแหน่ง | ก่อน | หลัง | เหตุผล |
| --- | --- | --- | --- | --- | --- |
| 1 | HIGH | `index.html:290,296,298,334–336` (+ keyframe `:292`) | `animation:rise … both` บน `.chips .chip`, `.enter`, `.answer *`, `.hero h1 .line` | `… backwards` และใช้ keyframe `lift` (ไม่มี blur) กับทุกตัว ยกเว้น h1 | fill `both` ค้างค่า `to{transform:none;filter:none}` ทำให้ `.chip:hover`/`.chip:active` (`:119,120,303`) ไม่มีผล และค้าง `filter:blur(0px)` บน `.composer` ซึ่งตัด backdrop-filter ของ `.composer form` (`:106`) |
| 2 | HIGH | `index.html:311` กับ `:304` | `.fan-card:hover{transform:translateY(-6px)}` ประกาศหลัง `.fan-card:active{scale(.98)}` | `.fan-card:hover:not(:active){transform:translateY(-3px)}` | specificity เท่ากัน (0,2,0) ตัวหลังชนะ บนเดสก์ท็อปกดการ์ดแล้วไม่ยุบเลย ระยะ 6px ยังมากกว่า tile (3px) และ chip (2px) ด้วย |
| 3 | MEDIUM | `index.html:328` | reveal ด้วย `filter: blur(2px)` 500ms บน `.as-grid`, `.promise-box`, `.beat` | ตัด blur ใช้ opacity + translate 400ms (`--duration-slow`) | การเบลอทั้ง section ขนาดใหญ่ (as-grid สูง ~1,400px บนมือถือ) ต้อง repaint ทุกเฟรม และ transitions-polish ห้ามใช้ blur กับ fade ธรรมดา ("never on a plain fade") |
| 4 | MEDIUM | `index.html:344–346` | `background` ใส่เฉพาะตอน `:hover`/selected | ย้าย `background:var(--color-surface)` ไปไว้ที่ `.tab .bg` | ตอนเอาเมาส์ออก background หายทันทีพร้อมกับที่ opacity เริ่ม fade จึงไม่เห็นการ fade ออก (snap) |
| 5 | MEDIUM | `index.html:772` | `select` เรียก `vt()` ทั้งตอนคลิกและตอนกดลูกศร | ข้าม View Transition เมื่อ `focus` เป็น true (มาจากคีย์บอร์ด) | การกระทำจากคีย์บอร์ดไม่ควรมีแอนิเมชัน (มาตรฐานข้อ 2) โค้ดเดิมก็ทำให้ข้อความแชทแสดงทันทีอยู่แล้ว (`play(p, true)`) แต่ pill ยังเลื่อน |
| 6 | MEDIUM | `index.html:351`, `:375` | `--ease-in-out` = `cubic-bezier(0.77,0,0.175,1)` บน tab-pill และความสูง FAQ | `var(--ease-smooth-out)` | เส้นโค้งนี้ช่วงต้นช้ามาก ผู้ใช้คลิกแล้วแทบไม่เห็นอะไรขยับใน ~60ms แรก ตาราง token กำหนดให้ position change / resize ใช้ smooth-out |
| 7 | MEDIUM | `index.html:350,352–356` + JS `:674` | `chat-card` และ `tile-0…23` มีชื่อ view-transition **ตลอดเวลา** | ตั้งชื่อ tile เฉพาะตอน filter, ตัด crossfade ของ chat-card, ตั้งชื่อ `.nav` | ทุกครั้งที่คลิกแท็บ เบราว์เซอร์ต้อง capture tile 24 ใบ + chat ทุกครั้ง; ระหว่าง VT องค์ประกอบที่มีชื่อจะลอยอยู่บน `.nav` sticky (z-index 50) จึงเห็น tile ทับ nav ชั่วขณะตอน filter; crossfade chat-card ทำให้หัวแชทที่เหมือนเดิมกระพริบ/เบลอ แล้วยังซ้อนกับแอนิเมชันข้อความที่มีอยู่แล้ว |
| 8 | MEDIUM | `index.html:384–391` | reduced-motion ไม่ครอบคลุม `::details-content`, `.fan-card:hover`, `.send:hover svg`, `.tile:hover .ask-txt svg`, `.links` scale/translate | เพิ่ม rule ตามข้อ 8 ด้านล่าง | `*{transition-duration:150ms!important}` (`:279`) ไม่จับ pseudo-element ความสูง FAQ จึงยัง animate 250ms; `.fan-card:hover` ที่ `:311` มาหลัง `:278` จึงชนะ |
| 9 | LOW | `index.html:151` | `.fan li` 640ms, stagger 60ms, 24px, `--ease-out` | `var(--duration-slow)`, stagger 40ms, `--distance-medium` 12px, `--ease-smooth-out` | เป็นค่าจากรุ่นก่อน ไม่อยู่บน grid; การ์ดสุดท้ายจบที่ 1,200ms ช้ากว่าส่วนอื่นของฮีโร่ (~960ms) |
| 10 | LOW | `index.html:330` | ring-line 900ms delay 300ms | `var(--duration-very-slow)` delay 200ms | เกิน token สูงสุด (500ms emphasis) เกือบเท่าตัว |
| 11 | LOW | `index.html:46,48,120,224` | `transition … transform 120ms` และ `:active{scale(.97/.98)}` ชุดเก่า | ลบทิ้ง (ถูก `:302–304` override หมดแล้ว) | dead code ทำให้เข้าใจผิดว่าค่าไหนใช้งานจริง |
| 12 | LOW | `index.html:303–304` | press ใช้ `--scale-medium` (0.97, token ของ dropdown open) / `--scale-small` | literal `0.96` สำหรับปุ่ม, `0.98` สำหรับการ์ดใหญ่ | ใช้ token ผิด usage; make-interfaces-feel-better กำหนด press = 0.96 |
| 13 | LOW | `index.html:364` | `.count{transition:opacity …}` | ลบ | ไม่มีโค้ดไหนเปลี่ยน opacity ของ `.count` |
| 14 | LOW | `index.html:316` | `.pill::after` (shadow ตอน scroll) positioned หลัง `.links` | เพิ่ม `z-index:-1` | เงาส่วนล่างวาดทับขอบบนของเมนู dropdown บนมือถือ |
| 15 | LOW | `index.html:61` | rainbow ring หมุน 1,400ms ทุกครั้งที่ textarea ได้ focus | หมุนเฉพาะครั้งแรก หรือใช้แค่ glow opacity | ผู้สูงอายุแตะช่องพิมพ์ซ้ำหลายครั้ง วงรุ้งหมุนทุกครั้งดึงความสนใจจากสิ่งที่กำลังพิมพ์ |
| 16 | LOW | `index.html:328` | ส่วนที่ยังไม่ reveal เป็น `opacity:0` | `@media print{.js .reveal{opacity:1;transform:none}}` | สั่งพิมพ์หน้าแล้ว section ที่ยังไม่เลื่อนผ่านจะว่างเปล่า |

### transitions review (เทียบ token ตาม usage)

`mockup/index.html`
1. `:151` — fan entrance: `640ms → var(--duration-slow)` (400ms), `60ms → var(--duration-stagger)`, `24px → var(--distance-medium)` ให้ตรงกับ chips ที่อยู่ในฮีโร่เดียวกัน
2. `:330` — ring-line emphasis: `900ms → var(--duration-very-slow)` (500ms)
3. `:328` — section reveal (content reveal): `var(--duration-very-slow) → var(--duration-slow)` และตัด `--blur-small` (fade ธรรมดาไม่ควรมี blur)
4. `:351` — tabs sliding: easing `--ease-in-out → --ease-smooth-out` ระยะเวลา 250ms ถูกแล้วและสมมาตรตามข้อยกเว้น
5. `:375` — accordion resize: `block-size` easing `--ease-in-out → --ease-smooth-out` ระยะเวลา 250ms สมมาตรถูกแล้ว
6. `:353–354` — chat-card text/content swap: ถ้าเก็บไว้ ควรสมมาตร 150/150 (text swap = `--duration-quick` ทั้งสองทาง) แต่แนะนำให้ตัดทิ้ง (ข้อ 7)
7. `:303` — press scale: `--scale-medium` ไม่มี usage ตรงกับ press → `no matching token usage` ใช้ literal 0.96
8. `:382` — CTA ring spin 1,600ms: `no matching token usage` (decorative ครั้งเดียว) ปล่อยไว้ได้
9. `:339–341` — chat message arrival 250ms, `--distance-base`, `scale(0.98)`, `--blur-small`: ตรง token ดีแล้ว
10. `:321–325` — mobile menu open 250 / close 150, smooth-out ทั้งคู่, origin ซ้ายบน (ฝั่งปุ่มเมนู): ถูกต้องทั้งหมด

ผลรวม stagger: chips 5×40 = 200ms ✓ · steps 2×40 = 80ms ✓ · reveal สูงสุด 2×60 = 120ms (cap 300ms) ✓ · fan 4×60 = 240ms ✓ แต่แต่ละใบนาน 640ms · ข้อความแชทห่างกัน 300ms เป็นจังหวะบทสนทนาโดยตั้งใจ (รวม ≤ 616ms) ✓
เส้นเวลาฮีโร่: h1 0–580ms · ไฮไลต์ 520–1,020ms · chips จบ 960ms · fan จบ 1,200ms ยอมรับได้สำหรับการเข้าเว็บครั้งแรก ยกเว้น fan ที่ควรดึงเข้ามา

Run `transitions polish` to apply these changes, or confirm any line to apply individually.

---

## Part 2 — สรุปตามระดับผลกระทบ

### 1. ความรู้สึกพัง (Feel-breaking)
- **ชิปฮีโร่ไม่ตอบสนอง hover/press** (ข้อ 1) ชิปเป็นทางเข้าหลักของผู้สูงอายุที่พิมพ์ไม่คล่อง ปุ่มที่กดแล้วไม่ยุบรู้สึกเหมือนไม่ได้กด
- **กดการ์ด fan แล้วไม่ยุบบนเดสก์ท็อป** (ข้อ 2)
- **backdrop-filter ของ composer หายไป** (ข้อ 1) ไม่ใช่ motion โดยตรง แต่เป็นผลข้างเคียงของ motion ที่ทำให้หน้าตาเปลี่ยน

### 2. ควรตัดหรือลด
- crossfade ของ chat-card (`:350–356`) ซ้ำซ้อนกับการที่ข้อความทยอยขึ้นอยู่แล้ว ตัดแล้วจะเหลือแค่ pill เลื่อน + ข้อความใหม่ทยอยขึ้น ซึ่งชัดเจนกว่า
- blur บน `.enter` (lead, composer, chips) และ `.answer` ใช้ blur ได้แค่หัวข้อ h1 ซึ่งเป็น "text reveal" ตาม token
- tab pill ตอนกดลูกศรคีย์บอร์ด
- วงรุ้งหมุนทุกครั้งที่ focus ช่องพิมพ์

### 3. Performance
- ตอนโหลดหน้ามี layer ที่ถูก filter พร้อมกันราว 10 ชั้น (h1 2 บรรทัด, lead, composer ที่ข้างในมี `::after` เบลอ 26px + backdrop-filter, ชิป 6 ตัว) ตรงกับช่วงที่โหลดฟอนต์และ LCP มือถือรุ่นเก่ามีโอกาสกระตุก
- reveal เบลอทั้ง section ขนาดใหญ่ (ข้อ 3)
- View Transition capture องค์ประกอบ 26 ชิ้นทุกครั้งที่คลิกแท็บ (ข้อ 7)
- `--ang` ใน `@property` หมุนเฉพาะ `::before` (เส้นขอบ 2px) ไม่ใช่ `::after` ที่เบลอ 26px เพราะ `inherits:false` จึงไม่หนักอย่างที่ดูเหมือน ✓

### 4. Interruptibility และ timing
- press ทุกจุดเป็น transition ✓ ขัดจังหวะได้ เมนูมือถือเป็น transition ✓ FAQ เป็น transition ✓
- `vt()` เมื่อมี transition ค้างอยู่จะเรียก `fn()` ตรง ๆ (`:612`) ใช้ได้ แต่ถ้าเรียก `activeVT.skipTransition()` ก่อนจะกันไม่ให้ DOM เปลี่ยนใต้ pseudo-element ที่ยัง animate อยู่
- `play()` เพิ่ม `.on` หลัง `wait(16)` (`:768`) ซึ่งไม่รับประกันว่าเบราว์เซอร์คำนวณ style ระหว่างนั้น ข้อความแรกอาจโผล่โดยไม่มี transition บางครั้ง ใช้ `requestAnimationFrame` สองชั้นแทนจะแน่นอนกว่า
- `.fan li` animate `translate` (individual property) ขณะที่ nth-child ตั้ง `transform: rotate() translateY()` ทั้งสองประกอบกันได้ ไม่ชนกัน ✓

### 5. Origin, ความเป็นกายภาพ, ความกลมกลืน
- เมนูมือถือ origin `0 0` อยู่ฝั่งเดียวกับปุ่มเมนู ✓ ข้อความแชทผู้ใช้ origin ขวาล่าง ฝั่งบอทซ้ายล่าง ✓
- ระยะยก hover ไม่เท่ากัน: chip 2px, tile 3px, fan 6px ควรใช้ 2–3px
- ไม่พบชื่อ view-transition ซ้ำ: `tab-pill` มีครั้งละ 1 ชิ้น, `tile-0…23` ไม่ซ้ำ, `li[hidden]` ไม่เข้าร่วม ✓ `:root{view-transition-name:none}` ถูกต้อง ปัญหามีแค่ลำดับการซ้อนกับ nav (ข้อ 7)

### 6. Accessibility
- hover ทุกจุดอยู่ใน `@media (hover:hover) and (pointer:fine)` ✓ smooth scroll gate ด้วย `no-preference` ✓ VT ถูกข้ามเมื่อ reduce ✓ (แต่อ่านค่าครั้งเดียวตอนโหลด ไม่ฟัง `change`)
- ส่วนที่ขาดอยู่ในข้อ 8 รวมถึงการหมุน `.pm` 45° ซึ่งยอมรับได้เพราะเป็นตัวบอกสถานะ
- `:277` `.fan li{transform:none!important}` ลบมุมเอียงของ fan ใน reduced-motion ไม่จำเป็น เพราะเป็นเลย์เอาต์ ไม่ใช่การเคลื่อนไหว
- การเคลื่อนไหวทุกจุดมีตัวบอกสถานะแบบนิ่งควบคู่ (สีพื้น, ป้าย, ข้อความ) ✓

---

## 8 การแก้ไข (ข้อความแทนที่แบบตรงตัว)

**1 · `index.html:290, 292, 296, 298, 334–336`** — fill `backwards` + keyframe ไม่มี blur
```css
/* 290 */ .hero h1 .line{display:inline-block;animation:rise var(--duration-very-slow) var(--ease-smooth-out) backwards}
/* 292 แทนที่ทั้งบรรทัด */ @keyframes rise{from{opacity:0;transform:translateY(var(--distance-medium));filter:blur(var(--blur-medium))}}
@keyframes lift{from{opacity:0;transform:translateY(var(--distance-medium))}}
/* 296 */ .enter{animation:lift var(--duration-slow) var(--ease-smooth-out) backwards}
/* 298 */ .chips .chip{animation:lift var(--duration-slow) var(--ease-smooth-out) backwards;animation-delay:calc(360ms + var(--k,0) * var(--duration-stagger))}
/* 334 */ .answer .card{animation:lift var(--duration-slow) var(--ease-smooth-out) backwards}
/* 335 */ .answer .you{animation:lift var(--duration-fast) var(--ease-smooth-out) backwards}
/* 336 */ .answer .steps li{animation:lift var(--duration-slow) var(--ease-smooth-out) backwards;animation-delay:calc(120ms + var(--k,0) * var(--duration-stagger))}
```

**2 · `index.html:311`**
```css
  .fan-card:hover:not(:active){transform:translateY(-3px)}
```

**3 · `index.html:328`**
```css
.js .reveal{opacity:0;transform:translateY(var(--distance-medium));transition:opacity var(--duration-slow) var(--ease-smooth-out),transform var(--duration-slow) var(--ease-smooth-out);transition-delay:calc(min(var(--k,0),5) * 60ms)}
```
และ `:329` → `.js .reveal.in{opacity:1;transform:none}` แล้วเพิ่ม `@media print{.js .reveal{opacity:1;transform:none}}`

**4 · `index.html:344–345`**
```css
.tab .bg{position:absolute;inset:0;z-index:-1;border-radius:inherit;background:var(--color-surface);opacity:0;transition:opacity var(--duration-quick) var(--ease-out)}
@media (hover:hover) and (pointer:fine){.tab:hover .bg{opacity:.6}}
```

**5 · `index.html:772`** — ข้ามแอนิเมชันเมื่อมาจากคีย์บอร์ด
```js
  const select = (i, focus) => focus ? selectNow(i, focus) : vt(() => selectNow(i, focus));
```

**6 · `index.html:351` และ `:375`** — easing ของ position/resize
```css
::view-transition-group(tab-pill){animation-duration:var(--duration-fast);animation-timing-function:var(--ease-smooth-out)}
.faq details::details-content{block-size:0;overflow:clip;opacity:0;transition:block-size var(--duration-fast) var(--ease-smooth-out),opacity var(--duration-fast) var(--ease-smooth-out),content-visibility var(--duration-fast) allow-discrete}
```

**7 · `index.html:350, 352–356` และ JS `:674–675`** — จำกัดชื่อ VT
CSS: ลบบรรทัด 350, 352, 353, 354, 355, 356 แล้วใส่แทนที่บรรทัด 350:
```css
.nav{view-transition-name:site-nav}
```
JS แทนที่บรรทัด 674–675:
```js
  const nameTiles = on => tiles.querySelectorAll('li').forEach((li, n) => { li.style.viewTransitionName = on ? 'tile-' + n : ''; li.style.viewTransitionClass = on ? 'tile-vt' : ''; });
  document.querySelectorAll('.filter input').forEach(r => r.addEventListener('change', () => { nameTiles(true); vt(() => filt(r.value)); (activeVT ? activeVT.finished : Promise.resolve()).finally(() => nameTiles(false)); }));
```

**8 · `index.html:384–391`** — เติม reduced-motion (ใส่ก่อน `}` ที่บรรทัด 391)
```css
  .fan-card:hover:not(:active),.send:hover svg,.tile:hover .ask-txt svg{transform:none}
  .links{transform:none!important}
  .faq details::details-content{transition-property:opacity,content-visibility}
```

ข้อ LOW ที่เหลือ (9–16) ไม่อยู่ใน 8 ข้อนี้: fan `:151`, ring-line `:330`, dead code `:46,48,120,224,364`, press 0.96, `z-index:-1` ที่ `:316`, วงรุ้งหมุนซ้ำ `:61`

---

## พิจารณาแล้วแต่ไม่แนะนำให้แก้

| ตำแหน่ง | สิ่งที่พิจารณา | เหตุที่ไม่แก้ |
| --- | --- | --- |
| `:339–341` | ทำข้อความแชทให้เร็วกว่า 300ms ต่อข้อความ | จังหวะ 300ms ช่วยให้ผู้สูงอายุอ่านทัน และ timer ถูกยกเลิกเมื่อเปลี่ยนแท็บ (`id !== run`) |
| `:374–378` | เลิก animate ความสูง FAQ | accordion เป็นข้อยกเว้นที่ token อนุญาต (250ms สมมาตร) และ `interpolate-size` ทำงานในเบราว์เซอร์ที่รองรับ `::details-content` เท่านั้น เบราว์เซอร์อื่นจะ snap อย่างปลอดภัย |
| `:368–371` | dasharray 24 ยาวกว่าเส้นจริง (~19.8) | เส้นวาดเสร็จที่ ~83% ของเวลา มองไม่ออกด้วยตา; ถ้าต้องการให้ตรงใช้ `pathLength="1"` + `stroke-dasharray:1` |
| `:382` | CTA ring หมุน 1,600ms | เกิดครั้งเดียวตอนเลื่อนถึง footer เป็นจังหวะฉลองที่เกิดไม่บ่อย และหมุนแค่ขอบ 2px |

## การตรวจสอบ

- ทำสำเนาไว้ที่ `/tmp/mt/` เพิ่ม probe ที่รอ 2.5 วินาทีแล้วใส่คลาสที่ตั้ง `transform:translateY(-2px)` ให้ชิป จากนั้นอ่านค่าด้วย `--dump-dom`:
  - ต้นฉบับ: `chip transform = matrix(1,0,0,1,0,0)` (ไม่ขยับ), animation `rise:finished:both`, `composer filter = blur(0px)`
  - ลบแค่ `to{}` ใน `rise`: ชิปขยับได้ (`…0,-2`) แต่ composer ยัง `blur(0px)` → แก้ไม่พอ
  - เปลี่ยนเป็น `backwards`: ชิป `…0,-2` และ composer `filter: none` → ยืนยันข้อแก้ 1
  - เบราว์เซอร์รองรับ `::details-content`, `startViewTransition`, `view-transition-class`
- ถ่ายภาพ 1440×900 ที่ virtual-time 120/450/800/1600ms: เห็นชิปเบลอทยอยขึ้น และแถบไฮไลต์ใต้ "บอกเรา" วาดเสร็จถูกตำแหน่ง แต่ virtual time ตรงกับเวลาจริงไม่แน่นอน เพราะต้องรอฟอนต์
- **ยังไม่ได้ตรวจ:** การดูทีละเฟรมที่ความเร็ว 10% ใน DevTools Animations panel, การทับกันของ tile กับ nav ระหว่าง VT (อนุมานจากกฎการซ้อนของ view-transition ยังไม่ได้ถ่ายภาพ), ประสิทธิภาพบนมือถือจริง, Safari
