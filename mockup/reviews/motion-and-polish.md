# รีวิว Motion และ Interface Polish: OneGov mockup

- **ไฟล์ที่รีวิว:** `mockup/index.html` (760 บรรทัด, CSS + JS inline, ไม่มี framework, ใช้ CSS ล้วน)
- **Skill ที่ใช้:** `review-animations` (พร้อม `STANDARDS.md`) และ `make-interfaces-feel-better` โหมด `full` (อ่าน `typography.md`, `surfaces.md`, `animations.md`, `icons.md`, `performance.md` ครบ)
- **บริบทที่ใช้ตัดสิน:** หน้า landing ของบริการภาครัฐ ผู้ใช้รวมผู้สูงอายุ โทนต้องน่าเชื่อถือและนิ่ง การเคลื่อนไหวจึงต้องมีหน้าที่ชัด และไม่แย่งความสนใจขณะอ่าน
- **ขอบเขต:** รีวิวอย่างเดียว ไม่ได้แก้ไฟล์ต้นฉบับ ค่าที่แนะนำทั้งหมดเขียนเป็น CSS ธรรมดาให้ตรงกับระบบที่ใช้อยู่ (ตัวแปร `--ease` ใน `:root` บรรทัด 21 คือ `cubic-bezier(.22,1,.36,1)` ซึ่งเป็น ease-out ที่แรงพอแล้ว ใช้ต่อได้)

ค่ากลางที่แนะนำให้เพิ่มใน `:root` (บรรทัด 13–22) เพื่อใช้ซ้ำในทุกข้อด้านล่าง:

```css
--ease: cubic-bezier(.23,1,.32,1);      /* ease-out แรง สำหรับเข้า/ออก */
--ease-io: cubic-bezier(.77,0,.175,1);  /* สำหรับของที่เคลื่อนบนจอ */
--dur-press: 150ms;
--dur-ui: 200ms;
--dur-enter: 400ms;
```

---

## ส่วนที่ 1: ตัดสินแอนิเมชันทีละตัว (keep / change / cut)

| # | แอนิเมชัน | ตำแหน่ง | ตัดสิน | ค่าที่ให้ใช้แทน |
| --- | --- | --- | --- | --- |
| A1 | Hero headline หล่นทีละ grapheme + blur | CSS 77–78, JS 607–626 | **change** | เลิกแยกทีละตัวอักษร ให้แยกเป็น 2 บรรทัด (`ติดต่อราชการเรื่องไหน` / `.hl`) แล้วใช้ `opacity 0→1`, `transform: translateY(8px)→none`, `filter: blur(4px)→none`, `400ms var(--ease)`, บรรทัดที่ 2 ดีเลย์ `100ms` |
| A2 | Glow แบบ conic หมุนรอบ composer ไม่หยุด | 81–85 | **cut** (เอาการหมุนออก เก็บ glow นิ่งไว้) | ลบ `animation:spin 10s linear infinite` และ `@property --a`/`@keyframes spin`; ตอน focus ใช้ `transition: opacity 200ms var(--ease), transform 200ms var(--ease)` + `transform: scale(1.02)` แทนการเปลี่ยน `inset` |
| A3 | Placeholder พิมพ์เองแบบ typewriter | JS 628–641 | **cut** | ใช้ placeholder นิ่ง `เล่าเรื่องที่อยากทำ หรือปัญหาที่อยากแจ้ง เช่น "ใบขับขี่จะหมดเดือนหน้า"` ตัวอย่างคำถามมีอยู่แล้วใน chips บรรทัด 297–304 |
| A4 | Answer panel โผล่ขึ้น (`rise`) | 104–105 | **change** | `animation: rise 300ms var(--ease) both`, `translateY(8px)` แทน `12px` |
| A5 | จุด typing กระพริบ | 122–125 | **keep** | ค่าเดิมใช้ได้ (1s, เฉพาะ opacity, แสดงแค่ 900ms) |
| A6 | Demo: ข้อความ/การ์ด task เลื่อนขึ้น | 139–140, 144–145 | **change** | `transition: opacity 300ms var(--ease), transform 300ms var(--ease)` แทน `transition: all .5s/.45s`; stagger task เดิม 180ms (บรรทัด 718) ลดเป็น `60ms` |
| A7 | Demo: พิมพ์ข้อความทีละตัว | JS 712 | **keep** | 35ms/ตัว อ่านทันและสื่อว่า "ผู้ใช้กำลังพิมพ์" |
| A8 | Demo: ไฮไลต์ `<mark>` | 141–142, JS 713–715 | **change** | `transition: background-color 200ms ease`; เอา `padding:0 .1em` ออกจาก `mark` (บรรทัด 141) เพราะทำให้ข้อความกระโดดตอนแทรก `<mark>` แล้วใช้ `box-shadow: 0 0 0 .1em #fff2a8` ใน `mark.on` แทน |
| A9 | Demo: progress bar วิ่ง | 152, JS 722–723 | **change** | เปลี่ยนจาก `width` เป็น `transform: scaleX(0)→scaleX(.6)→scaleX(1)`, `transform-origin: left`, `transition: transform 500ms var(--ease-io)` |
| A10 | Demo: สถานะ รอคิว → กำลังเตรียม → พร้อมแล้ว | 148–150, JS 721–725 | **change** | ใส่ `.status{min-width:6.5rem;text-align:center}` กัน column กลางของ grid ขยับเมื่อคำยาวขึ้น ใส่ `transition: background-color 200ms ease, color 200ms ease` |
| A11 | Demo: กล่องเตือน `.remind` จางเข้า | 153–154 | **change** | `transition: opacity 300ms var(--ease), transform 300ms var(--ease)` + เริ่มที่ `translateY(8px)` ให้เข้าชุดกับ task |
| A12 | Tabs หมุนเองทุก 5 วินาที | JS 734–752 | **cut** | ลบ `setInterval` ทั้งสองจุด (751, 752) และ listener `mouseenter/mouseleave` (750–751); เปลี่ยนแท็บเมื่อผู้ใช้กดเท่านั้น ถ้าอยากให้นุ่ม ให้ panel ที่เพิ่งแสดงจางเข้า `opacity 0→1, 150ms ease` |
| A13 | Reveal-on-scroll (~18 ชิ้น) | 258–259, JS 755–756 | **change** | `transform: translateY(8px)`, `transition: opacity 400ms var(--ease), transform 400ms var(--ease)`; การ์ดในกลุ่มเดียวกัน (`.three`, `.trust`) ใส่ `transition-delay` ทีละ `60ms`; และต้องซ่อนเฉพาะเมื่อ JS ทำงาน (ดู F6) |
| A14 | Chip ลอยขึ้นตอน hover | 96–97 | **change** | ไม่ต้องลอย เปลี่ยนแค่สี: `transition: background-color 150ms ease, border-color 150ms ease`; เพิ่ม `:active{transform:scale(.96)}` + `transition: transform 150ms var(--ease)`; ครอบ hover ด้วย `@media (hover:hover) and (pointer:fine)` |
| A15 | เครื่องหมาย + ใน FAQ หมุน 45° | 234–235 | **keep** (ปรับ easing) | `transition: transform 200ms var(--ease)` ค่าเดิม `.25s` ใช้ easing ค่า default `ease` ซึ่งอ่อนเกินไป |
| A16 | `scroll-behavior: smooth` | 24 | **keep** | ถูกปิดใน reduced-motion แล้ว (บรรทัด 262) |
| A17 | การกด (press) ปุ่มทั้งหมด | 36–41, 89–94, 186 | **เพิ่ม** | `.btn,.send,.icon-btn,.tab,.chip{transition:transform 150ms var(--ease),background-color 150ms ease}` และ `:active{transform:scale(.96)}` ตอนนี้ยังไม่มี press feedback เลย |

### ตารางข้อค้นพบด้าน motion (รูปแบบ Before / After / Why)

| Before | After | Why |
| --- | --- | --- |
| `.drop{animation:drop .9s var(--ease) both;animation-delay:calc(var(--i)*70ms)}` (77) กับ headline ~25 grapheme | แยกเป็น 2 บรรทัด, `400ms`, ดีเลย์บรรทัดละ `100ms`, `blur(4px)`, `translateY(8px)` | ตัวสุดท้ายเริ่มที่ ~1.75s และจบที่ ~2.6s นานเกินสำหรับข้อความที่สำคัญที่สุดของหน้า ผู้สูงอายุต้องรอถึงจะอ่านได้ นอกจากนี้ยังสร้าง ~25 layer ที่มี `filter: blur(8px)` พร้อมกัน |
| `.hero h1 .hl .drop{background:linear-gradient(...)}` (75) | ใส่ gradient ที่ `.hl` เท่านั้น (เลิกแยก span ตาม A1) | `.drop` เป็น `inline-block` ทำให้ gradient เริ่มใหม่ทุกตัวอักษร ไม่ไล่ต่อเนื่องทั้งวลี (ควรซูมตรวจใน browser จริง) |
| `animation:spin 10s linear infinite` บน pseudo ที่มี `filter:blur(18px)` (82) | glow นิ่ง `opacity:.22` ไม่มีการหมุน | การเคลื่อนไหวไม่หยุดข้างช่องพิมพ์หลักดึงสายตาตลอดเวลาโดยไม่มีหน้าที่ และต้องวาด blur ใหม่ทุกเฟรมเพราะ `--a` ผ่าน `@property` ทำงานบน main thread ไม่ใช่ compositor |
| `transition:opacity .25s,inset .25s` (82) | `transition: opacity 200ms var(--ease), transform 200ms var(--ease)` + `scale(1.02)` | `inset` เป็นค่าตำแหน่ง ทำให้ต้องคำนวณ layout ใหม่ |
| `setTimeout(tick, del ? 18 : 55)` placeholder เปลี่ยนเรื่อย ๆ (638) | placeholder นิ่ง | placeholder ที่ขยับตลอดอ่านยาก ผู้สูงอายุอาจคิดว่ามีคนกำลังพิมพ์ให้ และเครื่องหมาย `|` ปลอมดูเหมือนเคอร์เซอร์จริง |
| `.demo-msg{transition:all .5s ...}` (139), `.task{transition:all .45s ...}` (144) | ระบุ `opacity, transform` 300ms | `transition: all` ทำให้ทุก property ที่เปลี่ยน (เช่นสี/ขอบ) ถูก animate ไปด้วยโดยไม่ตั้งใจ |
| `.bar i{transition:width .8s ...}` (152) | `transform: scaleX()` + `transform-origin:left`, 500ms `var(--ease-io)` | `width` ทำให้คำนวณ layout ใหม่ทุกเฟรม; bar เคลื่อนบนจอจึงควรใช้ ease-in-out |
| `mark{padding:0 .1em}` (141) | ไม่มี padding ใช้ `box-shadow` ตอน `.on` | ตอน `innerHTML` แทนข้อความด้วย `<mark>` (714) ข้อความขยับและอาจตัดบรรทัดใหม่ |
| `setInterval(..., 5000)` เปลี่ยนแท็บเอง (751–752) | ไม่หมุนเอง | เนื้อหาเปลี่ยนขณะผู้ใช้กำลังอ่าน (ใน screenshot 12 วินาที หน้าเลื่อนไปแท็บที่ 3 แล้ว) หยุดเฉพาะตอน `mouseenter` จึงไม่หยุดบนมือถือหรือตอนใช้คีย์บอร์ด/โปรแกรมอ่านหน้าจอ ขัด WCAG 2.2.2 (Pause, Stop, Hide) |
| `.reveal{transform:translateY(16px);transition:... .7s}` (258) | `8px`, `400ms`, stagger 60ms ในกลุ่ม | 700ms เกินงบ UI 300ms มาก และหน้ามี reveal ~18 จุด ผู้ใช้จะเห็นของค่อย ๆ โผล่ตลอดการเลื่อน |
| `.chip:hover{transform:translateY(-1px)}` ไม่มี media gate (97) | เปลี่ยนแค่สี + gate `(hover:hover) and (pointer:fine)` | chip ถูก hover บ่อย การลอยไม่ช่วยอะไร และบนจอสัมผัสจะค้างสถานะ hover หลังแตะ |
| `.faq summary::after{transition:transform .25s}` (234) | `200ms var(--ease)` | easing ค่า default อ่อนเกินไป |
| reduced-motion: `*{transition:none!important}` (262) | เก็บ opacity ไว้: `transition-property: opacity, background-color, color !important; transition-duration: 150ms !important` และตั้ง `transform:none` ให้ `.reveal,.demo-msg,.task,.remind` | reduced motion ควรลดการเคลื่อนที่ ไม่ใช่ตัดทุกอย่าง การจางสั้น ๆ ยังช่วยให้เข้าใจการเปลี่ยนสถานะ ตอนนี้ `.remind` (153) ไม่อยู่ในรายการที่ override (263) แต่ยังแสดงได้เพราะ demo วิ่งด้วย `sleep(0)` |

### คำตัดสินด้าน motion แยกตามระดับผลกระทบ

1. **ทำให้ความรู้สึกเสีย:** Hero ใช้เวลา ~2.6s กว่าจะอ่านได้ (A1), แท็บเปลี่ยนเองระหว่างอ่าน (A12), placeholder ขยับตลอด (A3)
2. **ควรตัดหรือลดให้มาก:** glow หมุนไม่หยุด (A2), chip ลอยตอน hover (A14), reveal 700ms (A13)
3. **ประสิทธิภาพ:** `width` บน progress bar (A9), `inset` บน glow (A2), `transition: all` (A6), blur บน ~25 span (A1), conic + blur 18px ที่ต้องวาดใหม่ทุกเฟรม (A2)
4. **การขัดจังหวะและจังหวะเวลา:** ไม่มี press feedback (A17), stagger task 180ms ช้ากว่าช่วง 30–80ms (A6)
5. **ความเข้ากันของโทน:** โทนบริการรัฐต้องนิ่งและชัด การหมุน/พิมพ์เอง/หมุนแท็บ ทำให้ดูเหมือนหน้าโฆษณา
6. **การเข้าถึง:** ยังไม่มี hover gate, reduced-motion ตัด opacity ไปด้วย, แท็บหมุนเองไม่หยุดเมื่อ focus

**ผลตัดสินด้าน motion: Block** เพราะมี `transition: all` (139, 144), animate `width` ที่แก้เป็น transform ได้ง่าย (152), UI ใช้เวลาเกิน 300ms โดยไม่มีเหตุผล (77, 258) และมีการเคลื่อนไหวต่อเนื่องที่ไม่มีหน้าที่ (82, 638, 752)

---

## ส่วนที่ 2: Interface polish (make-interfaces-feel-better, โหมด full)

### ขอบเขตและสิ่งที่ตรวจ

| หมวด | สิ่งที่ตรวจ | ผล |
| --- | --- | --- |
| Typography | CSS 23–36, h1/h2/.lead/.sub, screenshot 1440px | 3 ข้อ |
| Surfaces | radius/shadow/border ทุก component (30–256), hit area ของปุ่มใน nav และ composer | 5 ข้อ |
| Animations | ส่วนที่ 1 ทั้งหมด + สถานะ hover/active/focus | 3 ข้อ (ที่เหลืออยู่ในส่วนที่ 1) |
| Icons | emoji/glyph ทั้งหน้า (297–304, 352–371, 381–386, 588 ฯลฯ) | 2 ข้อ |
| Performance | `will-change`, `transition` ทั้งหมด | ครอบคลุมในส่วนที่ 1 (A2, A6, A9), ไม่พบ `will-change` ที่ผิด |

### Minimum hit area

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| HIGH | `index.html:61` `.fs-group button`, `:62` `.lang` | `padding:.25rem .6rem` สูงจริงประมาณ 30px | `min-height:44px;min-width:44px;padding:0 .75rem` (`.lang` ใช้ `min-height:44px`) | ปุ่มปรับขนาดตัวอักษรมีไว้สำหรับผู้สูงอายุโดยตรง แต่เป็นปุ่มที่เล็กที่สุดในหน้า |
| MEDIUM | `index.html:89` `.icon-btn` | `width:40px;height:40px` | `44px` เท่ากับ `.send` (93) | เป็นหน้าที่ใช้บนมือถือ ไม่ใช่ desktop แบบแน่น ควรใช้ 44px |
| MEDIUM | `index.html:431, 466` ปุ่ม/ลิงก์ inline `padding:.4rem .9rem;font-size:.82–.85rem` (รวม `L()` ที่ 663) | สูงประมาณ 34–36px | สร้างคลาส `.btn-sm{min-height:44px;padding:0 1rem;font-size:.88rem}` แล้วใช้แทน inline style | ปุ่มลิงก์ไปหน่วยงานจริงคือ action หลักของคำตอบ |

### Hover / active / focus states

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | `index.html:30` | `:focus-visible{...;border-radius:6px}` | ลบ `border-radius:6px` ออก (outline วิ่งตาม radius ของ element เองอยู่แล้วใน browser ปัจจุบัน) | ตอน focus ปุ่มแบบ pill/chip/tab กลายเป็นมุม 6px รูปร่างกระโดด |
| MEDIUM | `index.html:242–243` vs `:39, :41` | `.final .btn-primary{background:#fff}` อยู่หลัง `.btn-primary:hover` ที่ specificity เท่ากัน | เพิ่ม `.final .btn-primary:hover{background:#e8eefb}` และ `.final .btn-ghost:hover{background:#ffffff33}` | ปุ่ม CTA ปิดท้ายทั้งสองปุ่มไม่มี hover feedback เลย |
| MEDIUM | `index.html:186` `.tab` | ไม่มี `:hover` | `@media (hover:hover){.tab:not([aria-selected=true]):hover{background:var(--bg-2);color:var(--ink)}}` + `transition: background-color 150ms ease, color 150ms ease` | ไม่มีสัญญาณว่ากดได้ ยิ่งเมื่อเลิกหมุนอัตโนมัติ (A12) |
| MEDIUM | `index.html:463` `.more-chips span.chip` | `<span class="chip">` ได้ `cursor:pointer` และลอยตอน hover (96–97) แต่กดไม่ได้ | ทำเป็น `<button class="chip" data-q="...">` ที่ถามได้จริง หรือใช้คลาส `.tag{cursor:default}` ไม่มี hover | ดูเหมือนกดได้แต่ไม่ทำอะไร ผู้ใช้จะคิดว่าเว็บเสีย |
| LOW | `index.html:98` vs `:97` `.chip.alert:hover` | hover เป็น `--blue-50` ทำให้ chip แจ้งปัญหาเสียสีแดง | `.chip.alert:hover{background:var(--red-50);border-color:#f3c6c1}` | สถานะ hover ควรคงความหมายของสี |
| LOW | `index.html:39, 41, 58, 92, 94, 254` | เปลี่ยนสี hover ทันทีไม่มี transition | `transition: background-color 150ms ease, color 150ms ease` | ตรงกับข้อ A17; การเปลี่ยนสีสั้น ๆ ดูนุ่มกว่าโดยไม่ช้า |

### Concentric border radius

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:81, 83, 86` | glow `inset:-6px;border-radius:26px` ครอบ composer `22px`; ตอน focus `inset:-12px` ยังเป็น 26px | `border-radius:28px` (22 + 6); ถ้าเปลี่ยนเป็น scale ตาม A2 radius เดียวพอ | วงแสงรอบนอกดูบีบที่มุม |
| LOW | `index.html:107` ใน `.phone-body` (385) | `.ai-card` 16px ภายใน phone ที่มุมในจริง 28px (38 − 10 border) ห่าง 16px | ค่าปัจจุบันใกล้เคียง เก็บได้ แต่ `.r-photo` 12px (169) กับ `.bubble-user` 18px ในกรอบเดียวกันควรใช้ระดับเดียวกัน (12px ทั้งคู่ หรือ 16px ทั้งคู่) | radius หลายค่าในพื้นที่เล็กเดียวกันทำให้ดูไม่เป็นชุด |

### Shadows for elevation, borders for structure

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:38, 86, 107, 134, 165, 198` | shadow 6 แบบที่ค่าไม่ซ้ำกัน (`0 6px 18px -6px`, `0 10px 40px -18px`, `0 8px 30px -20px`, `0 30px 60px -30px`, `0 30px 60px -25px`, `0 14px 34px -22px`) | สร้าง token 2 ระดับ: `--shadow-1: 0 0 0 1px #0f2c5c0f, 0 1px 2px -1px #0f2c5c14, 0 4px 12px -4px #0f2c5c14` (การ์ด/mini) และ `--shadow-2: 0 0 0 1px #0f2c5c0f, 0 24px 48px -24px #0f2c5c55` (window/phone/composer) | ค่า elevation ที่สุ่มทีละจุดทำให้ระดับความลึกไม่สม่ำเสมอ |
| LOW | `index.html:144, 207, 224` `.task`, `.card`, `.trust .t` | `border:1px solid var(--line)` ทำหน้าที่ยกการ์ด | `border:0; box-shadow:var(--shadow-1)` (คงเส้นคั่นแบบ dashed ใน `.steps`, `.svc`, `.r-row` ไว้ เพราะเป็นเส้นแบ่งโครงสร้าง) | shadow ที่โปร่งใสเข้ากับพื้นหลัง gradient ของ `.c1–.c3` (211) ได้ดีกว่าเส้นสีทึบ |

### Typography: text wrapping และ font smoothing

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | `index.html:367` h2 ของ section แจ้งปัญหา | ที่ 1440px คำ `หน่วยงาน` ถูกตัดเป็น `หน่วย` / `งาน` (เห็นใน screenshot) | `h1,h2,h3{text-wrap:balance}` (บรรทัด 34) และครอบคำที่ห้ามแยกด้วย `<span style="white-space:nowrap">ถูกหน่วยงาน</span>` | คำไทยที่แยกกลางคำอ่านยากและดูไม่เรียบร้อยสำหรับหน้าทางการ |
| LOW | `index.html:37` `.lead`, `:76` `.hero .sub` | `.sub` เหลือบรรทัดสุดท้ายสั้น `อ้างอิงทุกคำตอบ` | `.lead,.sub,p{text-wrap:pretty}` | ลดบรรทัดสุดท้ายที่โดดเดี่ยว |
| LOW | `index.html:24` | ไม่มี font smoothing | `html{-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale}` | ข้อความบน macOS ดูหนากว่าที่ออกแบบ |

### Icons

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| MEDIUM | ทั้งหน้า: `index.html:290–292, 297–304, 357–360, 381–386, 427–432, 520–525` และ glyph `↑ ↻ ↗ → ✓` (293, 346, 432, 467, 663, 725) | ใช้ emoji สีเป็นไอคอน ผสมกับตัวอักษรลูกศร | ใช้ SVG ชุดเดียว (เช่น Lucide) `stroke="currentColor"`, `stroke-width:2` ข้างข้อความน้ำหนัก 600 และ `1.5` ข้างข้อความ 400, ขนาด 20px ใน `.icon-btn`/chip และ 24px ใน `.ic` | emoji หน้าตาต่างกันใน Windows/Android/iOS (บางเครื่องเป็นกล่องสี่เหลี่ยม), ปรับสีตามสถานะ hover/disabled ไม่ได้ และทำให้หน้าดูไม่เป็นทางการ |
| LOW | `index.html:293` `.send` "↑" | ลูกศรจากฟอนต์ ตำแหน่งขึ้นกับ baseline ของ IBM Plex Sans Thai | SVG arrow-up 20px ใน `display:grid;place-items:center` | glyph ฟอนต์ไทยมีระยะบน/ล่างไม่เท่ากัน จึงจัดกลางทางสายตายาก |

### Optical alignment

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:663` (`L()`), `:432`, `:467` ปุ่มมีลูกศรท้าย; `:346` `.replay` มีไอคอนหน้า | padding ซ้าย/ขวาเท่ากัน | ด้านที่มีไอคอนลดลง 2px เช่น `padding:.4rem calc(.9rem - 2px) .4rem .9rem` | ไอคอนดูหนักกว่าข้อความ ปุ่มจึงดูเอียงไปด้านไอคอน |

### Tabular numbers

| Severity | Location | Before | After | Why |
| --- | --- | --- | --- | --- |
| LOW | `index.html:148` `.status` ใน demo | คำสถานะเปลี่ยนความยาว (รอคิว → กำลังเตรียม → ✓ พร้อมแล้ว) ทำให้ column `1fr` ตรงกลางหดและตัดบรรทัดใหม่ | `min-width:6.5rem;text-align:center` (ตัวเลขในหน้าเป็นค่านิ่ง จึงไม่ต้องใช้ `tabular-nums`) | layout ขยับขณะ demo วิ่ง หลักการเดียวกับ tabular-nums คือค่าที่เปลี่ยนต้องไม่ดัน layout |

### สิ่งที่พิจารณาแล้วแต่ไม่แนะนำให้แก้

| Location | ตัวเลือก | เหตุผลที่ไม่แก้ |
| --- | --- | --- |
| `index.html:99–100, 324–328` `.stats` | ใส่ `tabular-nums` ให้ 4,429 / 145 | เป็นตัวเลขนิ่งไม่มี count-up ตาม `typography.md` ไม่ต้องใช้ |
| `index.html:182, 402–404` เวลาใน timeline | ใส่ `tabular-nums` | ค่านิ่ง ไม่เรียงเป็นคอลัมน์ตัวเลข |
| `index.html:122–125` จุด typing | ตัดออกตามหลัก restraint | มีหน้าที่บอกสถานะ "กำลังตอบ" แสดงแค่ 900ms ใช้ opacity อย่างเดียว |
| `index.html:239, 246` `.final` 28px กับ `.status-box div` 14px | บังคับ concentric | padding 3.2rem (~58px) เกิน 24px จึงถือเป็นพื้นผิวแยก ตาม `surfaces.md` |
| ไม่มี `<img>` ในหน้า | image outline | ไม่มีรูปภาพจริง (`.r-photo` เป็น gradient) จึงไม่เกี่ยว |

### การตรวจสอบที่ทำ

- อ่าน `index.html` ครบ 760 บรรทัด และ `grep` หา `transition|animation|@keyframes|:hover|box-shadow|border-radius|setInterval|setTimeout` เพื่อยืนยันเลขบรรทัด
- Render ด้วย Chrome headless ที่ 1440×1400 และ 1440×6000 (`--virtual-time-budget=12000`) เห็นว่า: demo วิ่งจบทุก task, แท็บหมุนไปแท็บที่ 3 (`ภาษีและการเงิน`) เอง, h2 ตัดคำ `หน่วย/งาน`, placeholder ค้างกลางคำ `ต้องย้ายทะเบียนบ้า|`
- **Not verified:** การดูแอนิเมชันที่ความเร็ว 10% ใน DevTools Animations panel (headless ถ่ายได้แค่ภาพนิ่ง), การแสดงผลบนมือถือจริงและจอสัมผัส, Safari, การทำงานกับ screen reader, การไล่สี gradient ของ `.hl` แยกตัวอักษร (ข้อ A1) ต้องซูมตรวจใน browser จริง, ความลื่นของ conic glow บนเครื่องสเปกต่ำ

### ผลตัดสินด้าน polish: **Block**

ยังมีข้อ HIGH หนึ่งข้อ: ปุ่มปรับขนาดตัวอักษร (61) เล็กกว่า 44px ในหน้าที่กลุ่มเป้าหมายรวมผู้สูงอายุ ข้อ MEDIUM ที่ควรแก้ก่อนเอาไปให้คนอื่นรีวิว: focus ring เปลี่ยน radius (30), CTA ปิดท้ายไม่มี hover (242–243), chip ที่ดูเหมือนกดได้แต่กดไม่ได้ (463), h2 ตัดกลางคำ (367), ไอคอน emoji ปนกัน
