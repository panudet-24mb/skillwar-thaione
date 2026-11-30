# สรุปผลตรวจ mockup OneGov (`mockup/index.html`)

ตรวจแบบอ่านอย่างเดียวด้วย skill ด้าน UI/UX และ AI slop ที่มีในเครื่อง แยกเป็น 6 รายงาน:

| รายงาน | Skill ที่ใช้ | ผล |
|---|---|---|
| [hallmark.md](hallmark.md) | hallmark (audit) | 8 critical · 17 major · 9 minor · **ships as slop** |
| [anti-ui-slop.md](anti-ui-slop.md) | anti-ui-slop (+ hallmark anti-patterns) | Finish gate **FAIL** · 4 critical · 6 major · 3 minor (ไม่มี UIZZE MCP จึงไม่มีภาพอ้างอิง) |
| [impeccable.md](impeccable.md) | impeccable (critique + audit + detector) | Heuristics 20/32 · Technical 10/20 |
| [better-interface.md](better-interface.md) | better-interface + better-accessibility/layout/writing/typography/colors/ui | **Block** · 7 high |
| [guidelines-and-taste.md](guidelines-and-taste.md) | web-design-guidelines + design-taste-frontend | Pre-Flight **ไม่ผ่าน** |
| [motion-and-polish.md](motion-and-polish.md) | review-animations + make-interfaces-feel-better | **Block** · ตัดสินแอนิเมชัน 17 ตัว |

Skill ที่ไม่ได้ใช้: ใช้สร้างงาน ไม่ใช่ใช้ตรวจ (logo, banner, slides, animate) หรือซ้ำกับตัวที่ใช้แล้ว (ui-ux-pro-max, emil-design-eng, interface-review ซึ่งตรวจ diff ของ git แต่ workspace นี้ไม่ใช่ git repo)

## ข้อสรุปตรงกันทุกรายงาน

**เนื้อหาดี แต่หน้าตาเป็นแม่แบบ "AI startup"** และไม่เหมาะกับบริการรัฐ
ต้นเหตุหลักคือ mockup ลอกเทคนิคจาก `design.md` (playbook ของ woowey/2day ซึ่งเป็น SaaS ขายของ) มาเกือบครบ

### ต้องแก้ (ทุกรายงานหรือเกือบทุกรายงานชี้ตรงกัน)

| # | ปัญหา | ที่ไหน | วิธีแก้ |
|---|---|---|---|
| 1 | หัวเรื่องไล่สี + ตกลงมาทีละตัวพร้อม blur | L74, L77–78, JS ~L605–625 | ตัวอักษร navy ทึบ ไม่แตกตัวอักษร เน้นด้วยน้ำหนักหรือเส้นใต้ |
| 2 | แสง conic หมุนรอบกล่องถาม + พื้นลายจุด | L70–72, L80–85 | ตัดทิ้ง เหลือขอบ 2px สี navy |
| 3 | กรอบ browser ปลอม (จุด 3 สี) และกรอบมือถือปลอม | ~L134–137, L165–168, L351–407 | ตัดกรอบ แสดงการ์ดคำตอบจริงบนพื้นเรียบ ปุ่มในเดโมต้อง `inert` |
| 4 | Emoji เป็นไอคอนทั้งหน้า (รวม 👨🏻‍🔧 และ 💡) | chips, tabs, trust, feature list | ใช้ SVG icon ชุดเดียว หรือตัดไอคอน |
| 5 | โครงหน้าแบบ SaaS: hero กลาง → 3 ขั้น → ตารางเทียบ → การ์ด 6 ใบ → FAQ → แถบ CTA ไล่สี → footer 4 คอลัมน์, eyebrow 8 จุด, pastel gradient ราว 9 แบบ | ทั้งหน้า | ให้ **ป้ายสถานะ ออนไลน์ได้ครบ / บางส่วน / ต้องไปสำนักงาน** เป็นแกนของหน้า ตัดส่วน 3 ขั้นกับตารางเทียบ จำกัดสีเหลือ navy + เทา ส่วนเขียว เหลือง แดง ใช้เฉพาะป้ายสถานะ |
| 6 | Tabs หมุนเองทุก 5 วินาที หยุดแค่ตอน hover | ~L733–752 | ลบ auto-rotate (ผิด WCAG 2.2.2) |
| 7 | Placeholder พิมพ์เองวนไปเรื่อย ๆ | ~L627–641 | ใช้ข้อความนิ่ง เพราะ chips มีตัวอย่างอยู่แล้ว |
| 8 | Focus ring `#f5b400` ได้ contrast 1.84:1 และกล่องถาม `outline:none` | L27, L87 | `outline:3px solid var(--navy)` และบนพื้นเข้มใช้สีขาว |
| 9 | ข้อความ contrast ต่ำกว่า 4.5:1: eyebrow teal 3.97:1, placeholder 3.24:1, ตัวเล็กใน CTA 3.41:1 | L31, L88, L247 | teal `#0b746c`, placeholder `#5f6e85` |
| 10 | เมนูหายที่ ≤1180px โดยไม่มีปุ่มเมนูแทน | L64–65 | ปุ่ม "เมนู" พร้อม `aria-expanded` |
| 11 | ตัดคำไทยกลางคำ: "หน่วย/งาน" (1440px), "เรื่อ/งไหน" (320px) และใส่ letter-spacing กับอักษรไทย | H2 ส่วนแจ้งปัญหา, H1, `.eyebrow` | `nowrap` กลุ่มคำ, `text-wrap: balance`, letter-spacing 0 สำหรับไทย |
| 12 | คำสัญญาไม่ตรงกับเดโม: บอกว่ามีวันที่ข้อมูลและเบอร์เจ้าหน้าที่ แต่การ์ดคำตอบไม่มี, เดโมขึ้น "✓ พร้อมแล้ว" เหมือนจองแทน, "สถานะระบบ ● ปกติ" เป็นข้อมูลแต่ง | L539, L553, L571–574, การ์ดคำตอบ | ใส่วันที่และเบอร์หน่วยงานในทุกการ์ด เปลี่ยน progress เป็น checklist ที่ผู้ใช้ติ๊กเอง ตัดกล่องสถานะ |

### ควรแก้

- ปุ่มปรับขนาดตัวอักษรและตัวเลือกภาษาสูงราว 30px ควรอย่างน้อย 44px เพราะเป็นปุ่มสำหรับผู้สูงอายุโดยตรง ตัวหนังสือรองหลายจุดเล็ก 12–14px
- สีแดงใช้ผิดความหมาย: chip "แจ้งปัญหา" และป้าย "ต้องไปสำนักงาน" ดูเหมือนข้อผิดพลาด ควรเป็นเทาเข้มพร้อมคำนำหน้า
- ปุ่มที่กดแล้วไม่มีผล: ไมค์, กล้อง, ตำแหน่ง, ตั้งเตือน, ยืนยันส่งเรื่อง, ภาษาอังกฤษ และ chip ที่เป็น `<span>` แต่ลอยตอน hover
- ไม่มี state สำคัญ: ส่งคำถามว่าง, error, ไม่แน่ใจแล้วส่งต่อเจ้าหน้าที่, ขอสิทธิ์ไมค์/ตำแหน่ง, ส่งเรื่องสำเร็จหรือล้มเหลว
- Motion: `transition:all`, progress bar animate `width` (ควรเป็น `scaleX`), reveal 700ms ใน 18 จุด (ลดเหลือ 400ms/8px หรือตัด), reduced-motion ตัด opacity ด้วย
- หัวข้อข้ามจาก h2 ไป h4, sticky header บังหัว section เมื่อกดลิงก์ anchor (ต้องมี `scroll-margin-top`)

### สิ่งที่ควรเก็บไว้

- Hero ที่เป็นกล่องถาม + chip ตัวอย่างคำถาม
- ป้ายสถานะ "ออนไลน์ได้ครบ / บางส่วน / ต้องไปสำนักงาน" ซึ่งเป็นจุดเฉพาะของ OneGov ที่ชัดที่สุด
- การ์ด "ตรวจก่อนส่ง" ของการแจ้งปัญหา และ timeline สถานะ
- Copy ที่ยอมรับข้อจำกัดตรง ๆ ("ไม่ยื่นแทน" "ไม่ขอรหัสผ่าน") และการอ้างแหล่งข้อมูล
- ลิงก์ข้ามไปเนื้อหา, ปุ่มขนาดตัวอักษร, ตัวเลขจริงที่มีแหล่ง

## ข้อจำกัดของการตรวจ

- ยังไม่ได้ทดสอบ screen reader (VoiceOver, NVDA, TalkBack), axe/Lighthouse, อุปกรณ์จริง, Safari และการ render emoji บน Android/Windows รุ่นเก่า
- Chrome headless ย่อหน้าต่างไม่ต่ำกว่า ~500px จึงตรวจจอแคบผ่าน iframe 320/375/390px
- เลขบรรทัดอ้างอิงตามไฟล์ ณ วันตรวจ บางรายงานอาจคลาดกัน ±1–3 บรรทัด
