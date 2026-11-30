# รีวิว Motion และ Polish (v3): OneGov mockup

- **ไฟล์ที่รีวิว:** `mockup/index.html` (663 บรรทัด, CSS + JS inline) และ `mockup/tokens.css` (68 บรรทัด)
- **Skill ที่ใช้ครบทั้ง 4 ตัว:** `review-animations` (พร้อม `STANDARDS.md`), `make-interfaces-feel-better` โหมด `full`, `emil-design-eng` (กรอบตัดสินใจ: ควรขยับไหม, เพื่ออะไร, easing, ความเร็ว), `find-animation-opportunities` (Gate 4 ข้อ: ความถี่, หน้าที่, ความเร็ว, ช่วยหรือขวาง)
- **บริบท:** landing page แนวคิดผู้ช่วย AI ของรัฐ โทนพาสเทลสว่างแบบ woowey.ai (ตั้งใจ) ผู้ใช้รวมผู้สูงอายุ จึงตัดสินให้ motion ทุกตัวต้องมีหน้าที่ ไม่ขยับตลอดเวลา และไม่ขยับใต้มือขณะผู้ใช้กำลังอ่านหรือพิมพ์
- **ขอบเขต:** อ่านอย่างเดียว ไม่ได้แก้ไฟล์ต้นฉบับ ค่าที่แนะนำเขียนเป็น CSS ธรรมดาและตัวแปรใน `tokens.css` ตามระบบเดิม
- **หลักฐานที่ดู:** อ่านโค้ดทุกบรรทัด, ถ่ายภาพด้วย Chrome headless ขนาด 1440×6200 (`/tmp/a4.png`) และ 1440×1100 (`/tmp/a4hero.png`) ดู hero, fan, story, assistant, catalogue

ค่า easing ที่มีอยู่ (`tokens.css:65-66`) ใช้ได้ แต่แนะนำให้ปรับเป็นค่ามาตรฐานที่แรงกว่าเล็กน้อย และเพิ่ม duration กดปุ่ม:

```css
/* tokens.css:65-67 */
--ease-out: cubic-bezier(0.23, 1, 0.32, 1);
--ease-in-out: cubic-bezier(0.77, 0, 0.175, 1);
--dur-press: 140ms; --dur-short: 160ms; --dur-med: 240ms; --dur-long: 420ms;
```

---

## ส่วนที่ 1: ตัดสินแอนิเมชันทีละตัว (keep / change / cut)

| # | แอนิเมชัน | ตำแหน่ง | ตัดสิน | ค่าที่ให้ใช้ |
| --- | --- | --- | --- | --- |
| M1 | Hero entrance stagger (`.enter`) | `index.html:100-102`, ใช้ที่ 330, 331, 334, 347 | **keep + แก้ช่องโหว่** | ค่าเดิมดี (420ms, `translateY(10px)`, stagger 80ms อยู่ในช่วง 30–80ms, เล่นครั้งเดียว) แต่ `p.hint` บรรทัด 345 ไม่มี `.enter` จึงโผล่ทันทีก่อน composer ที่อยู่เหนือมัน ให้เพิ่ม `class="hint enter d2"` และ fan บรรทัด 358 ก็โผล่ที่ t=0 ขณะของด้านบนยังจางอยู่ ให้ใส่ `.enter` พร้อม `animation-delay:320ms` (หรือใช้ข้อเสนอ O1 แทน) |
| M2 | Rainbow conic ring หมุนตอน focus | `index.html:56-59` | **change** | ห้ามหมุนไม่สิ้นสุดขณะผู้ใช้พิมพ์ (6s linear infinite ทำให้ขอบช่องพิมพ์ขยับตลอดเวลาที่สายตาอยู่ตรงนั้น ผู้สูงอายุเสียสมาธิ) และ `--ang` เป็น `@property` ที่ต้อง repaint ทุกเฟรม บน `::after` ที่มี `filter:blur(26px)` ขนาดใหญ่ เป็นงานหนักบนมือถือรุ่นเก่า ให้เปลี่ยนเป็น: `.ring:focus-within::before{animation:spin 1400ms var(--ease-in-out) 1}` (หมุนรอบเดียวเพื่อบอกว่า "รับแล้ว" แล้วหยุดนิ่ง) และ `::after` ไม่หมุน ใช้แค่ `opacity .32 → .5` ด้วย `transition: opacity 240ms var(--ease-out)` ลบ `::after` ออกจาก selector บรรทัด 58 |
| M3 | Chip hover lift | `index.html:117-119` | **change** | เก็บไว้ แต่ครอบด้วย `@media (hover:hover) and (pointer:fine){ .chip:hover{transform:translateY(-2px)} }` (บนจอสัมผัส การแตะทำให้ chip ค้างลอย) และแก้ `:active` ให้ไม่กระโดด: `.chip:active{transform:translateY(0) scale(0.97);transition-duration:var(--dur-press)}` |
| M4 | Tile hover lift + เงา | `index.html:221-223` | **change** | ลดเป็น `translateY(-2px)` และย้ายเงาไป `::after` เพื่อ transition เฉพาะ opacity (การ transition `box-shadow` เป็นงาน paint): `.tile{position:relative}` `.tile::after{content:"";position:absolute;inset:0;border-radius:inherit;box-shadow:var(--shadow-card);opacity:0;transition:opacity var(--dur-short) var(--ease-out);pointer-events:none}` แล้วใน `@media (hover:hover) and (pointer:fine)` ใช้ `.tile:hover{transform:translateY(-2px)} .tile:hover::after{opacity:1}` ลบ `box-shadow` ออกจาก transition บรรทัด 221 `:active scale(0.98)` เก็บไว้ (การ์ดใหญ่ 0.96 จะดูยุบเกินไป) |
| M5 | Assistant tabs replay 380ms | JS `index.html:636-648`, CSS 188-189 | **change** | (ก) ข้อความแรกรอ 380ms ก่อนขึ้น ทำให้คลิกแล้วรู้สึกว่าไม่ตอบ ให้ข้อความแรกขึ้นทันทีใน frame ถัดไป ข้อความต่อไปห่าง 300ms: `for (const [k,m] of [...msgs.children].entries()) { await wait(k ? 300 : 16); ... }` (ระยะห่างยาวกว่า 80ms ได้ เพราะเป็นจังหวะบทสนทนาเชิงอธิบาย ไม่ใช่ stagger ของ UI) (ข) เมื่อเลือกด้วยปุ่มลูกศร/Home/End (`select(i, true)` บรรทัด 653-655) ให้แสดงข้อความทั้งหมดทันทีไม่ replay เพราะเป็นการกระทำจากคีย์บอร์ด: ส่ง `play(p, focus)` แล้ว `if (instant) { msgs.querySelectorAll('.msg').forEach(m=>m.classList.add('on')); }` (ค) กดแท็บที่เลือกอยู่แล้วไม่ต้องเล่นซ้ำ: ใน `select` ใส่ `if (tabs[i].getAttribute('aria-selected')==='true' && started) return;` (ง) `.msg` transition ใช้ 240ms `var(--ease-out)` และ `translateY(6px)` |
| M6 | Replay ครั้งแรกเมื่อเห็น | `index.html:658-659` | **keep** | `threshold:0.35` และเล่นครั้งเดียวถูกต้อง |
| M7 | Answer card fade | `index.html:130`, JS 597 | **change** | การ์ดจางเข้า 260ms แต่ฟอง `.you` (คำถามของผู้ใช้) โผล่ทันที สองชิ้นไม่ไปด้วยกัน ให้เพิ่ม `.answer .you{animation:enter 200ms var(--ease-out) both}` และ `.answer .card{animation:enter var(--dur-med) var(--ease-out) 60ms both}` ใช้ `translateY(8px)` (สร้าง keyframe `enter-sm` ที่ 8px หรือส่งตัวแปร) |
| M8 | FAQ plus หมุน 45° | `index.html:247-248` | **keep + เสริม** | การหมุน + เป็น × บอกสถานะได้ดี 160ms ease-out อยู่ในงบ เพิ่มเพียง `transition:transform 200ms var(--ease-out), background-color var(--dur-short) ease` และ `details[open] .pm{background:var(--color-dark);color:var(--color-on-dark)}` เพื่อให้มีสัญญาณที่ไม่ใช่ motion อย่างเดียว เนื้อหาคำตอบเปิดทันทีถือว่าดีแล้วสำหรับผู้สูงอายุ |
| M9 | Fan 3D `rotateY` ใต้ hero | `index.html:149-152`, 358-364 | **change** | `rotateY(±18deg) translateZ(-40px)` ทำให้ตัวอักษร 14.7px (`--text-xs`) บนการ์ดริมเอียงและเบลอจากการ rasterize ในภาพจับจอ การ์ดริมสูงไม่เท่ากันและดูบิด อีกทั้งการ์ดหน้าตาเหมือนปุ่มแต่ `aria-hidden` และคลิกไม่ได้ ผู้สูงอายุจะกดแล้วไม่มีอะไรเกิด ให้เปลี่ยนเป็นพัด 2D แบบ woowey: `.fan{perspective:none}` `.fan li{transform-origin:50% 140%}` `:nth-child(1){transform:rotate(-8deg) translateY(28px)}` `:nth-child(2){transform:rotate(-4deg) translateY(8px)}` `:nth-child(3){transform:none}` `:nth-child(4){transform:rotate(4deg) translateY(8px)}` `:nth-child(5){transform:rotate(8deg) translateY(28px)}` และทำให้กดได้จริง (เป็น `<button data-q>` เอา `aria-hidden` ออก) หรือถ้าตั้งใจให้เป็นภาพประดับ ให้ใส่ `cursor:default` และลดเหลือ 3 ใบ |
| M10 | ปุ่ม `.btn` กด `scale(0.97)` | `index.html:43-45` | **keep** | 120ms ease-out ตรงงบกดปุ่ม 100–160ms |
| M11 | Smooth scroll หลังกด tile | JS `index.html:603` | **keep** | เคารพ reduced motion แล้ว |
| M12 | Reduced motion | `index.html:268-272` | **change** | `transition-duration:0ms!important` ตัด opacity/สีทิ้งหมด ทำให้ข้อความในแชตและการ์ดคำตอบ "กระโดด" เข้ามา ตามหลักต้องอ่อนลง ไม่ใช่เป็นศูนย์ ให้เปลี่ยนเป็น: `*,*::before,*::after{animation-duration:1ms!important;animation-iteration-count:1!important}` `.enter,.answer .card,.answer .you{animation:fade 200ms ease both!important}` `@keyframes fade{from{opacity:0}}` `.msg{transform:none;transition:opacity 200ms ease}` `.chip:hover,.tile:hover,.fan li{transform:none}` และใน JS `wait` บรรทัด 494 ให้ใช้ `reduce ? 120 : ms` เพื่อให้ข้อความยังมาเป็นลำดับแบบนุ่ม |

---

## ส่วนที่ 2: ตารางข้อค้นพบ motion (review-animations)

| Before | After | Why |
| --- | --- | --- |
| `index.html:58` `animation:spin 6s linear infinite` บน `::before` และ `::after` | `.ring:focus-within::before{animation:spin 1400ms var(--ease-in-out) 1}` เท่านั้น | หมุนตลอดขณะพิมพ์ดึงสายตา และ repaint ชั้น blur 26px ทุกเฟรม |
| `index.html:639` `await wait(380)` ก่อนข้อความแรก | ข้อความแรก 16ms ถัดไป 300ms | ผลตอบสนองต่อคลิกต้องเริ่มทันที |
| `index.html:653-655` ปุ่มลูกศรเลือกแท็บแล้ว replay | แสดงข้อความทันทีเมื่อมาจากคีย์บอร์ด | ไม่ animate การกระทำจากคีย์บอร์ด |
| `index.html:118` `.chip:hover` ไม่ gate | ครอบ `@media (hover:hover) and (pointer:fine)` | จอสัมผัสทำให้ hover ค้าง |
| `index.html:222` `.tile:hover` ไม่ gate และ transition `box-shadow` | gate + เงาบน `::after` transition เฉพาะ `opacity` | GPU-only และไม่ค้างบนมือถือ |
| `index.html:345` hint ไม่มี `.enter` | `class="hint enter d2"` | ของที่อยู่ใต้ composer โผล่ก่อน composer ผิดลำดับ |
| `index.html:130` การ์ดเข้า แต่ `.you` ไม่เข้า | `.you` 200ms + การ์ดดีเลย์ 60ms | คู่คำถาม-คำตอบต้องเคลื่อนเป็นชุดเดียวกัน |
| `index.html:269` reduced motion ตั้ง duration เป็น 0 | เก็บ opacity 200ms ตัดเฉพาะการเคลื่อนที่ | reduced motion คือ "อ่อนลง" ไม่ใช่ "ไม่มี" |
| `index.html:151-152` `rotateY(±18deg) translateZ(-40px)` | `rotate(±4/±8deg) translateY(8/28px)` origin `50% 140%` | ตัวอักษรเอียงอ่านยาก การ์ดดูบิด |

**Verdict (review-animations):** **Block** จนกว่าจะแก้ M2 (การหมุนไม่สิ้นสุดใต้ช่องพิมพ์ + repaint) และ M5(ข) (animate การกระทำจากคีย์บอร์ด) ข้ออื่นเป็นระดับ timing, hover gating และ accessibility ที่แก้ง่าย

1. **Feel-breaking:** M5(ก) คลิกแล้วรอ 380ms, M2 ขอบช่องพิมพ์หมุนตลอด
2. **Missed simplifications:** M9 ลดมุม fan หรือลดจำนวนใบ, M2 ตัดการหมุนชั้น blur
3. **Performance:** M2 `@property` + `filter:blur(26px)` repaint ทุกเฟรม, M4 transition `box-shadow`
4. **Interruptibility & timing:** M5(ค) กดแท็บเดิมซ้ำแล้วเริ่มใหม่จากศูนย์, M7 จังหวะคู่ฟองไม่สัมพันธ์
5. **Origin & cohesion:** M9 พัด 3D ไม่เข้ากับบุคลิก 2D แบนนุ่มของทั้งหน้า
6. **Accessibility:** M3/M4 hover ไม่ gate, M12 reduced motion ตัดหมดจนข้อความกระโดด

---

## ส่วนที่ 3: Interface polish (make-interfaces-feel-better, โหมด full)

### ขอบเขตที่ตรวจ

| หมวด | หลักฐานที่ตรวจ | ผล |
| --- | --- | --- |
| Typography | `index.html:20-24`, 36-37, 216, 263; ภาพ hero/catalogue | 2 ข้อ |
| Surfaces | radius/padding ของ composer, chip, chat, tile, fs, nav pill; `tokens.css:58-63` | 5 ข้อ |
| Animations | ส่วนที่ 1 และ 2 ด้านบน | ดูส่วนที่ 1 |
| Icons | `svg.i` บรรทัด 34, symbol 291-313, `.photo svg` 199 | 2 ข้อ |
| Performance | transition property ทุกตัว, ไม่มี `transition: all`, ไม่มี `will-change` | 1 ข้อ (M2/M4) |

### Concentric border radius

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | `index.html:104-105`, 113 | composer `border-radius:28px`, padding ขวา 18px ล่าง 13.5px, ปุ่มส่ง 48px (รัศมี 24) อยู่ที่มุม | form padding `var(--space-sm) var(--space-sm) var(--space-xs) var(--space-sm)` คงเดิม แต่ตั้ง `.composer,.composer form{border-radius:38px}` (24 + 13.5 ≈ 38) | ปุ่มกลมใหญ่ชิดมุมที่โค้งน้อยกว่า ทำให้มุมล่างขวาดูบีบ เห็นชัดในภาพ hero |
| MEDIUM | `index.html:56` | `.ring::before{inset:-2px;border-radius:inherit}` ได้ 28px บนกล่องที่ใหญ่กว่า 2px | `border-radius:calc(38px + 2px)` (หรือ `calc(var(--r-composer) + 2px)` ถ้าตั้งตัวแปร) | ขอบรุ้งด้านนอกต้องโค้งมากกว่ากล่องด้านในเท่ากับระยะห่าง ไม่งั้นมุมขอบรุ้งหนาไม่เท่ากัน |
| LOW | `index.html:82-83` | `.fs` pill padding 2px ปุ่มด้านใน 40px | padding `2px` เก็บ, ปุ่มเป็น 44px (ดู hit area) | pill ซ้อน pill เป็น concentric อยู่แล้ว แค่ขนาดยังเล็ก |
| LOW | `tokens.css:58`, `index.html:75`, 133 | `.logo i` 26px รัศมี 8px, `.av` 28px รัศมี 9px | ใช้สัดส่วนเดียว `border-radius:30%` ทั้งสอง | squircle ของแบรนด์ควรโค้งเท่ากันทุกขนาด |

(ตรวจแล้วผ่าน: `.chip` รัศมี 22 = dot 16 + padding 6 พอดี, `.fs` และ nav `.pill` เป็น pill ซ้อน pill)

### Shadows แทน border สำหรับความลึก

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | `tokens.css:62` | `--shadow-card: 0 1px 0 #fff8 inset, 0 18px 40px -24px oklch(30% 0.08 265 / 0.35)` ชั้นเดียว | `--shadow-card: 0 0 0 1px oklch(30% 0.05 265 / 0.05), 0 1px 2px oklch(30% 0.05 265 / 0.06), 0 6px 12px -4px oklch(30% 0.06 265 / 0.06), 0 20px 40px -20px oklch(30% 0.08 265 / 0.18)` | เงาหลายชั้นโปร่งแสงให้ความลึกนุ่มแบบ woowey ชั้นเดียวที่ spread ติดลบมากดูเหมือนเงาลอยแยกจากการ์ด |
| LOW | `index.html:117`, 213, 111 | chip, filter, `.extra` ใช้ `inset 0 0 0 1.5px var(--color-rule)` เป็นขอบ | chip และ `.extra`: `box-shadow:0 0 0 1px oklch(30% 0.05 265 / 0.07), 0 1px 2px oklch(30% 0.05 265 / 0.06)` ; filter ที่ไม่ได้เลือกคงขอบเดิมไว้ (เป็นขอบเชิงโครงสร้าง) | ปุ่มบนพื้นพาสเทลดูยกขึ้นนุ่มกว่าเส้นขอบเทา |

### Optical alignment

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:50`, ปุ่มที่มีไอคอนต่อท้าย (582, 588) และนำหน้า (578, 588) | `.btn.sm` padding ซ้ายขวาเท่ากัน | `.btn:has(> svg:last-child){padding-inline-end:calc(var(--space-sm) - 3px)}` `.btn:has(> svg:first-child){padding-inline-start:calc(var(--space-sm) - 3px)}` | ด้านที่มีไอคอนดูโล่งกว่าด้านตัวอักษร ต้องลดลงเล็กน้อยให้ดูสมดุล |
| LOW | `index.html:113` | ลูกศรขึ้นในปุ่มส่งอยู่กึ่งกลางเรขาคณิต | `.send svg{transform:translateY(-1px)}` | หัวลูกศรหนักด้านบน มองแล้วดูต่ำไปเล็กน้อย |

### Tabular numbers และ typography

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | `index.html:216` | `.count` ตัวเลข proportional เปลี่ยนเมื่อกดตัวกรอง ("แสดง 8 จาก 23") | เพิ่ม `font-variant-numeric:tabular-nums` | ตัวเลขที่เปลี่ยนค่าทำให้บรรทัดขยับ |
| LOW | `index.html:263`, 191 | `.hot b` เป็น mono แต่ไม่ได้ระบุ tabular; เบอร์โทรใน `.bot small` (619) เป็นฟอนต์ body | `.hot b{font-variant-numeric:tabular-nums}` และห่อเบอร์ในแชตด้วย `<b class="mono">` เหมือนการ์ดคำตอบ (589) | เบอร์โทรเป็นข้อมูลที่ผู้สูงอายุต้องจด ควรเด่นและแสดงแบบเดียวกันทุกที่ |
| LOW | `index.html:23` | `p{margin:0}` ไม่มีการตัดบรรทัดแบบ pretty | `p{margin:0;text-wrap:pretty}` | ลดคำเดี่ยวตกบรรทัดท้ายในการ์ด story/tile |

### Hover, active และ hit area

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| HIGH | `index.html:50`, 83 | `.btn.sm` สูง 38px, `.fs button` 40px (ปุ่มขนาดตัวอักษรคือปุ่มที่ผู้สูงอายุต้องใช้ที่สุด) | `.btn.sm{min-height:var(--tap)}` และ `.fs button{min-width:var(--tap);min-height:var(--tap)}` | ผู้ใช้หลักรวมผู้สูงอายุ เป้ากดต้อง 44px ทุกตัว |
| MEDIUM | `index.html:111`, 83, 175, 213 | `.extra`, `.fs button`, `.tab`, `.filter span` ไม่มี press feedback | เพิ่ม `transition:transform var(--dur-press) var(--ease-out)` และ `:active{transform:scale(0.96)}` (`.tab` ใช้ `scale(0.98)` เพราะกว้าง; filter ใช้ `.filter input:active+span`) | ทุกสิ่งที่กดได้ต้องตอบรับการกด |
| MEDIUM | `index.html:181` | `.tab[aria-selected=false] span span{display:none}` คำอธิบายหุบ/กาง ทำให้แท็บอื่นเลื่อนตำแหน่งใต้เมาส์ทันทีที่คลิก | แสดงคำอธิบายทุกแท็บตลอด ใช้ `color` แยกสถานะ: ไม่เลือก `color:var(--color-ink-2)`, เลือก `var(--color-ink)` | ปุ่มที่กระโดดหนีหลังคลิกทำให้ผู้สูงอายุกดผิด และเป็นเงื่อนไขของข้อเสนอ O2 |
| LOW | `index.html:224`, 541 | ลูกศร `.tile .top` นิ่งตอน hover | ใน hover gate: `.tile:hover .top svg{transform:translateX(2px)}` transition `transform 160ms var(--ease-out)` | ชี้ว่าการ์ดพาไปต่อได้ ขยับน้อยพอสำหรับความถี่ระดับหลายครั้ง |

### Icons

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:199` | `.photo svg` 2.4rem ใช้ `stroke-width:2` บน viewBox 24 เส้นจริงหนาราว 3.6px | `.photo svg{stroke-width:1.5}` | ไอคอนชุดเดียวกันควรมีน้ำหนักเส้นที่มองเห็นใกล้กัน |
| LOW | `index.html:34`, symbol `i-car` บรรทัด 296 | `i-car` มีจุดไฟหน้า `r=.5` ที่หายเมื่อย่อเหลือ 18px | วาดใหม่ด้วยเส้นล้วน หรือลบจุดออก | รายละเอียดเล็กกว่าเส้นจะกลายเป็นจุดสกปรกที่ขนาดเล็ก |

(ผ่าน: ไอคอนทุกตัวเป็นชุดเดียว stroke 2 ใช้ `currentColor`, `i-part` ที่เป็นครึ่งวงทึบเป็นการใช้ fill บอกสถานะโดยตั้งใจ)

### Considered but rejected

| Location | Candidate | Rejected because |
| --- | --- | --- |
| `index.html:183`, 190 | ทำ `.bot` (20px) ให้ concentric กับ `.chat` (28px, padding 27px) | สูตรได้รัศมีภายในราว 1px ซึ่งใช้ไม่ได้ ระยะ padding ใหญ่พอที่ตาไม่จับคู่สองมุมนี้แล้ว |
| `index.html:236` | ให้ `.promise li` concentric กับ `.promise-box` | padding 54px ห่างเกินกว่าจะเห็นความสัมพันธ์ |
| `index.html:198` | ใส่ outline 1px ให้ `.photo` | เป็นพื้นเข้มบนพื้นขาว ขอบชัดอยู่แล้ว |
| `index.html:223` | เปลี่ยน `.tile:active` เป็น 0.96 | การ์ดกว้าง ~300px ยุบ 4% ดูมากเกิน 0.98 เหมาะกว่า |
| `index.html:501-504` | ทำ transition ตอนเปลี่ยนขนาดตัวอักษร | ทั้งหน้าเปลี่ยน layout การขยับยิ่งทำให้หลงตำแหน่ง เปลี่ยนทันทีดีที่สุด |

### Verification และ verdict

- **ที่รันจริง:** Chrome headless 1440×6200 และ 1440×1100 ตามคำสั่งที่ให้มา ดูภาพ hero (composer, chips, fan), story, assistant (แท็บ 01 เปิดอยู่ ข้อความครบ), catalogue
- **Not verified:** การเล่น motion ที่ 10% ใน DevTools Animations panel, สถานะ focus ของ composer (การหมุน), hover/active จริง, จอสัมผัส, `prefers-reduced-motion` จริง ทั้งหมดตัดสินจากโค้ด
- **Verdict:** **Block** (มี HIGH เรื่อง hit area 38/40px และ motion ระดับ Block ใน M2, M5)

---

## ส่วนที่ 4: โอกาสเพิ่ม motion (find-animation-opportunities) สูงสุด 3 ข้อ

ทุกข้อผ่าน Gate 4 ข้อ ใช้ `transform`/`opacity` เท่านั้น เคารพ reduced motion และ gate hover

| # | Location | Today | Purpose | Frequency | Suggested motion |
| --- | --- | --- | --- | --- | --- |
| O1 | `index.html:149-152`, 358 | fan โผล่นิ่งตั้งแต่ t=0 | Delight + Explanation (บอกว่า "บริการมากมายอยู่ใต้ช่องถามเดียว") | ครั้งเดียวต่อการเข้าหน้า | ใช้พัด 2D จาก M9 แล้วให้ "คลี่" ครั้งเดียว: `.fan li{animation:fan-in 640ms var(--ease-out) both}` delay `320ms + 60ms × index` (320, 380, 440, 500, 560ms) `@keyframes fan-in{from{opacity:0;transform:rotate(0) translateY(40px)}}` (ค่า `to` คือ transform ของแต่ละใบ ให้ตั้งผ่าน `--r`/`--y` ต่อใบแล้ว `transform:rotate(var(--r)) translateY(var(--y))` ใช้ทั้งใน rule และ `to`) hover ใน `@media (hover:hover) and (pointer:fine)`: `.fan li:hover{transform:rotate(0) translateY(-6px)}` `transition:transform 240ms var(--ease-out)` reduced motion: opacity อย่างเดียว 200ms |
| O2 | `index.html:174-177`, JS 643-648 | พื้นขาวของแท็บที่เลือกกระโดดไปแท็บใหม่ | Spatial consistency (ตาตามได้ว่าเลือกอะไรอยู่) | ไม่กี่ครั้งต่อการเข้าหน้า | ทำหลังแก้ข้อ `index.html:181` (แสดงคำอธิบายทุกแท็บ ให้ความสูงคงที่) ใช้ตัวบ่งชี้ชิ้นเดียว: `.tabs{position:relative}` `.tabs::before{content:"";position:absolute;inset-inline:0;top:0;height:var(--h);transform:translateY(var(--y));border-radius:var(--radius-md);background:var(--color-surface);box-shadow:var(--shadow-card),inset 0 0 0 1px var(--color-rule);transition:transform 260ms var(--ease-in-out),height 0ms;z-index:0}` ใน `select` ตั้ง `--y`/`--h` จาก `tabs[i].offsetTop/offsetHeight` (ตั้งบน `.tabs` ตัวเดียว ไม่มีลูกที่ต้อง recalc เพราะ pseudo-element เป็นตัวเดียวที่อ่าน) และลบ `background`/`box-shadow` ออกจาก `.tab[aria-selected=true]` เมื่อเลือกด้วยคีย์บอร์ดให้ `transition-duration:0ms` reduced motion: `transition:none` |
| O3 | JS `index.html:641`, CSS 204 | กด "ยืนยันส่งเรื่อง" แล้วแถบปุ่มถูกแทนด้วยข้อความสำเร็จทันที | Feedback + Delight (ช่วงสำเร็จ เกิดน้อย) | หายาก | `.done-msg{animation:done-in 280ms var(--ease-out) both}` `@keyframes done-in{from{opacity:0;transform:scale(0.97) translateY(4px)}}` ใส่ไอคอน `i-ok` นำหน้าข้อความ แล้ววาดเครื่องหมายถูก: `path{stroke-dasharray:14;stroke-dashoffset:14;animation:draw 320ms var(--ease-out) 120ms forwards}` `@keyframes draw{to{stroke-dashoffset:0}}` ห้ามเด้ง (bounce 0) เพราะเป็นงานราชการ reduced motion: opacity 200ms, เครื่องหมายถูกแสดงเต็มทันที |

### Rejected candidates

- `index.html:424-432` ตัวกรอง catalogue ให้ tile จาง/stagger เมื่อกรอง **Rejected: Function** ผู้ใช้กำลังหาบริการและอ่านป้ายสถานะ การให้การ์ดขยับระหว่างอ่านขวางงาน และ layout เปลี่ยนอยู่แล้ว
- ทุก section ให้ fade ขึ้นตอน scroll **Rejected: Purpose + Function** เป็น "ดูสวย" ไม่ใช่หน้าที่ ผู้สูงอายุที่เลื่อนช้าจะเห็นเนื้อหาว่างชั่วขณะ และเครื่องมือจับภาพ/โปรแกรมอ่านจอเห็นของที่ซ่อน
- Glow ใน hero ตามเมาส์ (`index.html:95-96`) **Rejected: Function** มีชั้น blur ใหญ่อยู่แล้ว ตามเมาส์แล้ว repaint ทั้งพื้น และไม่ช่วยงานใด
- Marquee โลโก้หน่วยงาน/บริการวิ่งไม่หยุด **Rejected: Frequency + Accessibility** การเคลื่อนไหวต่อเนื่องเกิน 5 วินาทีต้องมีปุ่มหยุด (WCAG 2.2.2) และแย่งสายตาจากช่องถาม
- เนื้อหา FAQ กางด้วยความสูง (`index.html:244-249`) **Rejected: Speed/Function** ต้อง animate ความสูง และผู้สูงอายุได้ประโยชน์จากการเปิดทันทีมากกว่า

### Verdict

หน้านี้มี motion เกือบพอดีแล้ว ปัญหาหลักคือขยับในจังหวะที่ผิด (หมุนตลอดขณะพิมพ์, รอก่อนตอบคลิก, replay ตอนกดคีย์บอร์ด) มากกว่าขาด motion ข้อเสนอที่คุ้มที่สุดคือ **O1 พัดการ์ดคลี่ครั้งเดียวใต้ hero** เพราะได้ทั้งการแก้พัด 3D ที่อ่านยาก และให้ความรู้สึกแบบ woowey ในจุดที่เห็นแค่ครั้งเดียว ใช้ `improve-animations plan <O1>` เพื่อแปลงเป็นแผนลงมือ

---

## Top 6 fixes (เรียงตามผลกระทบ)

1. `index.html:58` ring: เปลี่ยนเป็น `.ring:focus-within::before{animation:spin 1400ms var(--ease-in-out) 1}` เอา `::after` ออกจาก selector (ให้เหลือแค่ opacity บรรทัด 59)
2. `index.html:639` + 643-655 replay: ข้อความแรก 16ms ถัดไป 300ms; เลือกด้วยคีย์บอร์ดแสดงทันที; กดแท็บเดิมไม่เล่นซ้ำ
3. `index.html:50`, 83 hit area: `.btn.sm{min-height:var(--tap)}`, `.fs button{min-width:var(--tap);min-height:var(--tap)}`
4. `index.html:151-152` fan: `rotate(-8/-4/0/4/8deg) translateY(28/8/0/8/28px)` origin `50% 140%` ไม่มี perspective และทำให้กดได้
5. `index.html:104-105`, 56 radius: composer และ form `38px`, `.ring::before{border-radius:40px}`
6. `index.html:118`, 222, 269 hover/reduced motion: gate hover ด้วย `(hover:hover) and (pointer:fine)`, เงา tile ย้ายไป `::after` opacity, reduced motion เก็บ opacity 200ms แทน 0ms
