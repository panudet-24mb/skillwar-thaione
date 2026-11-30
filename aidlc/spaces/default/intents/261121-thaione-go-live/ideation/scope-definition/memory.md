<!-- INVARIANT: examples are single-line HTML comments so a fresh template parses to total=0 (MEMORY_EMPTY). Do NOT un-comment or split across lines. t100 guards this. -->
> This file is kept up to date automatically while the stage runs.

## Interpretations
- 2026-11-21T10:15:11Z — ประเด็นที่ผู้ตรวจยกไว้ใน Intent Capture และผู้ใช้รับไว้เป็นความเสี่ยง: R-01 (ภาษาและ LINE) ถามใน Q1-Q2, R-02 (วันส่งบริการ OTP) ถามใน Q7, R-06 (ใครรับคำขอหลังวันที่ 30) ถามใน Q4, R-05 (เกณฑ์ 90% ใช้กับตัวเลขวันนำเสนอ) ถือตาม Q16 ของ Intent Capture; ส่วน R-03 (ที่มาของแต้ม Wallet) และ R-04 (ความยินยอมก่อนส่งต่อพาร์ตเนอร์และผู้ดูรายงาน) เป็นรายละเอียดเชิงฟังก์ชัน จึงยกไป Requirements Analysis เพื่อไม่ให้คำถามขั้นนี้เกินขอบเขต
<!-- example: 2026-05-29T10:14:32Z — chose REST over GraphQL; the consuming team only needs CRUD, revisit if subscriptions land -->

## Deviations
<!-- example: 2026-05-29T10:14:32Z — skipped the optional caching layer the stage prose suggested; the dataset is small enough that it adds risk -->

## Tradeoffs
<!-- example: 2026-05-29T10:14:32Z — picked TDD over BDD this run; the team is unit-first and the domain is well-understood -->

## Open questions
<!-- example: 2026-05-29T10:14:32Z — confirm the retention window with compliance before the next stage hardens the schema -->
