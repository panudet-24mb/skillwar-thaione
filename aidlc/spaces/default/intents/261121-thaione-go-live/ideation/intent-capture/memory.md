<!-- INVARIANT: examples are single-line HTML comments so a fresh template parses to total=0 (MEMORY_EMPTY). Do NOT un-comment or split across lines. t100 guards this. -->
> This file is kept up to date automatically while the stage runs.

## Interpretations
- 2026-11-21T09:01:07Z — ผู้ใช้กำหนดว่าหลังบ้านต้องเป็น Rust ("หลังงบ้านฉันอยากให้เป็น rust นะ") ระหว่างจัดแผน; กฎช่วง ideation ห้ามใส่ tech stack ในเอกสาร ideation จึงไม่ใส่ไว้ใน intent-statement แต่จดไว้ที่นี่เพื่อส่งต่อเป็นข้อที่ตัดสินแล้วให้ practices-discovery, domain-design และ infrastructure-design โดยไม่ถามซ้ำ
<!-- example: 2026-05-29T10:14:32Z — chose REST over GraphQL; the consuming team only needs CRUD, revisit if subscriptions land -->

## Deviations
<!-- example: 2026-05-29T10:14:32Z — skipped the optional caching layer the stage prose suggested; the dataset is small enough that it adds risk -->

## Tradeoffs
<!-- example: 2026-05-29T10:14:32Z — picked TDD over BDD this run; the team is unit-first and the domain is well-understood -->

## Open questions
- 2026-11-21T09:35:02Z — คำตอบรอบแรกขัดกันเรื่องเวลากับขอบเขต (นำเสนอนักลงทุน 30 พ.ย. 2026 อีก 9 วัน แต่เลือกทุกปัญหา ทุกกลุ่มผู้ใช้ ยื่นคำขอจริง และตู้/CCTV/IoT/Wallet) และเรื่องธุรกิจกับหน่วยงานเป็นผู้ใช้กลุ่มแรกแต่ยังไม่มีบริการพาร์ตเนอร์; เพิ่มคำถาม Q9-Q14 ให้ตัดสินก่อนเขียนเอกสาร ส่วนคำตอบข้อ 7 "เป็นปุ่มแต่กดไปจริง เขียนว่าเร็วๆนี้" อ่านว่าเป็นปุ่มเชื่อม ThaID/NDID ที่ยังกดใช้ไม่ได้จริงและติดป้ายว่าเร็ว ๆ นี้ และ "เดะชั้น ส่ง API OTP ให้" อ่านว่าผู้ใช้จะส่งข้อมูล API สำหรับส่ง OTP มาให้ ทั้งสองข้อจะให้ผู้ใช้ยืนยันในสรุปคำตอบ
<!-- example: 2026-05-29T10:14:32Z — confirm the retention window with compliance before the next stage hardens the schema -->
