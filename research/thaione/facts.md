# ThaiOne: ข้อเท็จจริงจากการค้นคว้า (รอบที่ 2)

> ThaiOne คือแนวคิดสตาร์ทอัพที่ทำจุดบริการ AI จุดเดียว เชื่อมประชาชน ชาวต่างชาติในไทย บริษัทเอกชน และหน่วยงานรัฐ
> ไฟล์นี้ต่อยอดจาก [onegov/README.md](../onegov/README.md) และ [onegov/06-platform-data-law-competitors.md](../onegov/06-platform-data-law-competitors.md) จึงไม่ทวนเรื่องที่มีแล้ว ได้แก่ ข้อมูลคู่มือประชาชน ก.พ.ร., GDX, ภาพรวม ThaID/NDID, PDPA ม.26/28-29, X-Road และ GOV.UK Chat
> วันที่ค้นคว้า: ปลายปี 2569 (ราว พ.ย. 2569)
> ป้ายในไฟล์: "(ไม่ใช่แหล่งทางการ)" คือสื่อ บริษัทเอกชน หรือสำนักกฎหมาย ส่วน "ไม่ยืนยัน" คือหาแหล่งยืนยันไม่เจอในรอบนี้
> เนื้อหาเรียบเรียงใหม่จากแหล่งอ้างอิง ไม่ได้คัดลอกยาว ประเด็นกฎหมายเป็นข้อมูลเบื้องต้น ไม่ใช่ความเห็นทางกฎหมาย
> ข้อจำกัด: เครื่องมือค้นหาส่งผลภาษาไทยจากเว็บรัฐมาน้อยมาก และหลายเว็บทางการ (สปสช., สธ., pdpc.or.th, DLT) ดึงเนื้อหาไม่ได้ ข้อเท็จจริงหลายข้อจึงมาจากสื่อภาษาอังกฤษ

---

## 1. ตู้ตรวจสุขภาพ/telemedicine และมาตรฐานแลกเปลี่ยนข้อมูลสุขภาพ

### 1.1 ตู้ที่มีอยู่จริง

| โครงการ | สิ่งที่วัด/ทำ | การเชื่อมต่อ | แหล่ง |
|---|---|---|---|
| **"ตู้ห่วงใย" (Care Box) ของ สปสช.** ตู้แรกเปิดเดือน พ.ย. 2567 ที่ชุมชนสหกรณ์เคหสถานเจริญชัยนิมิตใหม่ เขตจตุจักร | วัดอุณหภูมิ ชีพจร การหายใจ ความดัน ส่วนสูง และน้ำหนัก แล้ววิดีโอคอลกับแพทย์ รักษาได้ 42 กลุ่มอาการ รับยาที่บ้านหรือที่ร้านยาในระบบบัตรทองได้ ตู้หนึ่งรับได้ราว 72 คนต่อวัน | ส่งค่าที่วัดไปยัง "สถานีสุขภาพออนไลน์" ที่มีแพทย์เวรอ่านผลและสั่งยา พัฒนาร่วมกับบริษัท Touch Technology ตอนเปิดตัวตั้งเป้าเพิ่มอีก 49 ตู้ใน กทม. แล้วขยายไปต่างจังหวัด และจะติดที่สถานีกลางกรุงเทพอภิวัฒน์กับชุมชนดินแดง | [T1 (ไม่ใช่แหล่งทางการ, The Nation อ้างคำพูด รมว.สธ. และเลขาธิการ สปสช.)] |
| **ร้านยาในระบบบัตรทอง (Common Illness)** | ร้านยาประเมิน รักษา และติดตามอาการเจ็บป่วยเล็กน้อย 32 กลุ่มอาการ | เบิกจ่ายในระบบหลักประกันสุขภาพถ้วนหน้า ระยะนำร่องเริ่มกับร้านยาราว 500 แห่ง | [T2 (ไม่ใช่แหล่งทางการ, preprint)], [T3 (ไม่ใช่แหล่งทางการ, Lexology)] |
| **ตู้ telemedicine งานวิจัย (NCD)** | ตู้ที่ฝังเซนเซอร์แบบไม่เจาะเลือด ติดตามผู้ป่วยโรคเรื้อรัง 8 เดือน ค่าเฉลี่ยน้ำตาลขณะอดอาหารลดจาก 148 เป็น 130 mg/dL และความดันตัวบนจาก 152 เป็น 138 mmHg | ตู้ส่งข้อมูลถึงเซิร์ฟเวอร์ผ่าน LoRa, 5G หรือ Wi-Fi | [T4 (งานวิจัย, MDPI Sensors 2567)] |
| **ตู้ในโรงพยาบาล** | ตัวอย่าง: รพ.กรุงเทพให้เสียบบัตรประชาชนหรือสแกนพาสปอร์ตเพื่อลงทะเบียนและรอคิว และมี Asthma Smart Kiosk ที่ รพ.พุทธชินราช พิษณุโลก (ร่วมกับ AstraZeneca) | ตู้เป็นของโรงพยาบาลเอง เชื่อม HIS ภายใน | [T5 (เว็บ รพ.เอกชน)], [T6 (ไม่ใช่แหล่งทางการ)] |
| **7-Eleven** | ไม่พบตู้ตรวจสุขภาพใน 7-Eleven (ไม่ยืนยัน) แอป 7-Eleven TH มีบริการปรึกษาเภสัชกรทางแชตหรือวิดีโอ และสั่งยาส่งผ่าน 7Delivery | ไม่ทราบ | [T7 (Google Play)] |

**การเชื่อมกับ HIS ของโรงพยาบาล**: ไม่พบสเปกทางการว่าตู้ห่วงใยส่งข้อมูลเข้า HIS หรือ Health Link อย่างไร (ไม่ยืนยัน) แหล่งที่พบบอกแค่ว่าข้อมูลไปที่สถานีแพทย์ออนไลน์ของผู้ให้บริการ [T1]

### 1.2 มาตรฐานและระบบแลกเปลี่ยนข้อมูลสุขภาพของไทย

- **Health Link** (healthlink.go.th) ดำเนินการโดยสถาบันข้อมูลขนาดใหญ่ (BDI) เป็นระบบ HIE ระดับประเทศ ระบบแปลงข้อมูลจาก HIS หลายยี่ห้อให้เป็นมาตรฐานเดียว มีการเข้ารหัส การกำหนดสิทธิ์ และการตรวจสอบการใช้งาน [T8]
  - ประชาชนสมัครผ่านแอปเป๋าตัง แอป ThaID หรือสมัครที่โรงพยาบาล [T8]
  - ส.ค. 2567 สถานพยาบาลรัฐและเอกชนเข้าร่วมแล้วมากกว่า 400 แห่ง ประชาชนลงทะเบียนฟรี (ทำร่วมกันระหว่างกระทรวงดิจิทัลฯ และ สธ.) [T9 (thailand.go.th)]
  - **ใครเชื่อมได้**: แหล่งที่พบพูดถึงแค่สถานพยาบาล ไม่พบช่องทางให้บริษัทที่ไม่ใช่สถานพยาบาล (เช่น ผู้ให้บริการตู้) เชื่อมเอง (ไม่ยืนยัน)
- **MOPH Cloud** เป็นคลังข้อมูลสุขภาพขนาดใหญ่ของ สธ. ใช้วิเคราะห์และวางแผน [T9]
- **คณะกรรมการระบบสุขภาพดิจิทัลแห่งชาติ** (ปลายปี 2568) อนุมัติมาตรการเชื่อมระบบข้อมูลสาธารณสุขที่กระจัดกระจาย รวมถึงเชื่อมข้อมูลสถานพยาบาลของ สธ. ในภูมิภาคกับของ กทม. ซึ่งปัจจุบันส่งข้อมูลเข้า Health Link, หมอพร้อม และ Public Health Cloud สธ. ยอมรับเองว่าไทยยังไม่มีกฎหมายกลางเรื่องแลกเปลี่ยนข้อมูลสุขภาพ จึงกำลังร่าง **พ.ร.บ.สุขภาพดิจิทัล** ที่รองรับการแชร์ข้อมูล AI และ telemedicine [T10 (ไม่ใช่แหล่งทางการ, Healthcare IT News)] มีรายงานว่าจะทำแอป "หมอพร้อม+" เป็น super app ด้านสุขภาพ [T11 (ไม่ใช่แหล่งทางการ)]
- **FHIR**: SIL-TH ทำ FHIR Implementation Guide ร่วมกับ สธ. ได้แก่ **MoPH-PC-1** ที่แปลงชุดข้อมูล 43 แฟ้มของหน่วยบริการปฐมภูมิเป็น FHIR และ **(Draft) TH Core** ที่กรมการแพทย์สนับสนุนและเปิดรับความเห็นสาธารณะ นอกจากนี้ยังมี IG มะเร็ง ประคับประคอง ทันตกรรม และทะเบียนไต [T12 (ไม่ใช่แหล่งทางการ, SIL-TH)] ยังไม่พบประกาศว่า สธ. บังคับใช้ FHIR เป็นมาตรฐานทางการ (ไม่ยืนยัน)
- **ข้อมูลอ่อนไหว**: ข้อมูลสุขภาพเป็นข้อมูลอ่อนไหวตาม PDPA ม.26 (ดูไฟล์ 06) ข้อมูลที่ตู้วัดได้ (ความดัน น้ำหนัก) จึงต้องได้รับความยินยอมโดยชัดแจ้ง คปภ. เพิ่งปรับแนวปฏิบัติคุ้มครองข้อมูลของบริษัทประกัน (พ.ค. 2569) เรื่องฐานทางกฎหมายในการใช้ข้อมูลอ่อนไหวเพื่อพิจารณารับประกัน คำนวณเบี้ย และพิจารณาสินไหม [T13 (ไม่ใช่แหล่งทางการ, Baker McKenzie)] ข้อนี้สำคัญถ้า ThaiOne ส่งข้อมูลสุขภาพจากตู้ให้บริษัทประกัน

---

## 2. ThaID / Digital ID สำหรับเอกชน และ e-KYC ประกัน

### 2.1 ThaID กับเอกชน
- คำอธิบายแอป ThaID บน store ปี 2569 ยังเขียนว่าจะใช้กับหน่วยงานเอกชนได้ "ในอนาคต" [T14 (Google Play/Aptoide)] ตอนเปิดตัวปี 2566 สื่อรายงานว่า ThaID เหมาะกับทั้งรัฐและเอกชน เช่น ธนาคาร โรงเรียน ห้าง และโรงพยาบาล [T15 (ไม่ใช่แหล่งทางการ)] **ไม่พบประกาศทางการปี 2568-2569 ที่เปิดให้บริษัทเอกชนเชื่อม ThaID เป็นการทั่วไป (ไม่ยืนยัน)**
- ผู้อำนวยการ ETDA ระบุว่าปี 2569 เป็นปีที่ขยายการใช้ Digital ID ไปยังภาคเอกชน ธุรกิจ แรงงานข้ามชาติ และกลุ่มเปราะบาง (ภายใต้ Digital ID Framework ระยะ 2 ปี 2568-2570) [T16 (ไม่ใช่แหล่งทางการ, Biometric Update อ้าง ETDA)] รายละเอียดที่เกี่ยวกับ ThaiOne:
  - บัญชี Digital ID สะสมมากกว่า 162.63 ล้านบัญชี บนแพลตฟอร์มอย่าง ThaID และ NDID
  - ETDA ทำงานกับ **สำนักงานตรวจคนเข้าเมือง** สร้างแหล่งยืนยันตัวตนชาวต่างชาติให้ผู้ให้บริการใช้ตรวจ credential ได้ และจะนำร่องกับนักท่องเที่ยวและแรงงานข้ามชาติ
  - กำลังทำกลไกยืนยัน **ความสัมพันธ์ระหว่างบุคคลกับผู้ดูแล/ผู้แทน** (ผู้สูงอายุ ผู้เยาว์ ผู้พิการ) สำหรับบริการสุขภาพและบริการรัฐ
  - ทดสอบ sandbox การยืนยันผู้มีอำนาจของนิติบุคคล และ **หนังสือมอบอำนาจดิจิทัล** กับกรมสรรพากร DBD และกรมศุลกากร
  - มีโครงการนำร่อง verifiable credentials / กระเป๋าเอกสารดิจิทัล (บัตรประชาชน ใบขับขี่ วุฒิการศึกษา)

### 2.2 NDID สำหรับบริษัท
- ข้อมูลภาพรวมอยู่ในไฟล์ 06 แล้ว เพิ่มเติมคือบริษัทเอกชนต่างประเทศใช้ NDID จริง เช่น Wise ใช้ NDID ยืนยันตัวตนคนไทยตอนเปิดบัญชีหลายสกุลเงินหรือสั่งบัตร [T17 (เว็บช่วยเหลือ Wise)]
- **ค่าธรรมเนียมต่อธุรกรรม รายการ attribute และระยะเวลา onboarding ไม่มีเผยแพร่** [T18 (ไม่ใช่แหล่งทางการ)]

### 2.3 e-KYC ประกันภัย/ประกันชีวิต
- สำนักกฎหมายรายหนึ่งระบุว่าไม่มีกฎ e-KYC เฉพาะธุรกิจประกัน บริษัทประกันจึงต้องทำให้กระบวนการ e-KYC ผ่านเกณฑ์ KYC ทั่วไปตาม พ.ร.บ.ป้องกันและปราบปรามการฟอกเงิน พ.ศ. 2542 [T19 (ไม่ใช่แหล่งทางการ, Baker McKenzie, บทความเก่า อาจล้าสมัย)]
- บริษัทประกันมีบริการ eKYC ของตัวเองแล้ว เช่น Prudential ประเทศไทย อ้างหน้าที่ตามกฎหมายฟอกเงิน [T20]
- ก.ล.ต. กำหนดให้บริษัทที่ได้รับอนุญาตและสมัคร NDID ต้องทำตามแนวทาง e-KYC (เส้นตายเลื่อนไปถึง 1 ม.ค. 2564) [T21 (sec.or.th)] ธปท. มีเกณฑ์ KYC สำหรับเปิดใช้ e-Money แยกต่างหาก [T22 (bot.or.th)]
- **คปภ. เปิดระบบ Open Insurance** (ราว พ.ย. 2569) เริ่มโครงการตั้งแต่ เม.ย. 2568 ร่วมกับสมาคมประกันชีวิตไทยและสมาคมประกันวินาศภัยไทย ข้อมูลจะเชื่อมกันตามความยินยอมของเจ้าของข้อมูล และใช้ **การยืนยันตัวตนแบบมาตรฐานเดียวกัน** คปภ. สั่งให้ทุกบริษัทจัดทำแผน งบ และทดสอบการเชื่อมต่อ [T23 (ไม่ใช่แหล่งทางการ, Asia Insurance Review)]
- **บริษัทประกันรับ NDID/ThaID เพื่อต่ออายุกรมธรรม์ออนไลน์ได้หรือไม่: ไม่ยืนยัน** ข่าวปี 2563 ระบุว่าบริการยืนยันตัวตนตามมาตรฐาน NDID ของ AIS ใช้กับการซื้อประกันชีวิตได้ [T24 (ไม่ใช่แหล่งทางการ, sponsored content)] แต่ไม่พบประกาศ คปภ. ที่ระบุวิธีพิสูจน์ตัวตนสำหรับการต่ออายุ ต้องถามบริษัทประกันหรือ คปภ. โดยตรง

---

## 3. เครื่องมือสร้างฟอร์ม / แพลตฟอร์ม e-Service ของรัฐ

- **ไม่พบเครื่องมือสร้างฟอร์มกลางของ DGA ที่เปิดให้หน่วยงานสร้างฟอร์มเอง** (ชื่ออย่าง GovForm หรือ e-Form กลาง) ในรอบนี้ (ไม่ยืนยันว่าไม่มี)
- **Platforms Code**: DGA ทำระบบออกแบบ (design system) ระดับชาติ มีคอมโพเนนต์และเทมเพลตใช้ซ้ำได้มากกว่า 75 ชิ้น และมี "ตราความน่าเชื่อถือ" (trust stamp) รับรองเว็บรัฐ [T25 (ไม่ใช่แหล่งทางการ, เอกสารรางวัล CXPA)] ถ้า ThaiOne ทำหน้าจอให้รัฐ ควรใช้ระบบนี้
- **e-Saraban** เป็นแพลตฟอร์มรับส่งหนังสือราชการระหว่างหน่วยงาน (OECD อ้างถึง) [T26 (OECD)]
- **Biz Portal / ทางรัฐ**: ไม่พบคู่มือ onboarding สาธารณะสำหรับหน่วยงานที่จะนำบริการเข้าทางรัฐ (ซ้ำกับไฟล์ 06 ไม่มีข้อมูลใหม่)
- **ตัวอย่างแพลตฟอร์มที่หน่วยงานรับไปใช้เองได้**: **Traffy Fondue** (NECTEC) แพลตฟอร์มรับแจ้งปัญหาเมืองผ่าน LINE ใน กทม. มีเรื่องแจ้งครบ 1 ล้านเรื่องเมื่อ ก.ค. 2568 แก้แล้วราว 801,000 เรื่อง ความพึงพอใจ 81% [T27 (ไม่ใช่แหล่งทางการ, The Nation)] ตัวเลขช่วง มิ.ย. 2569 คือแจ้งมากกว่า 1.3 ล้านเรื่องใน 4 ปี และ กทม. แก้แล้วมากกว่า 1 ล้านเรื่อง [T28 (ไม่ใช่แหล่งทางการ, Thairath)] งานวิจัยประเมินว่าช่วยภาครัฐประหยัดได้ราว 2.14 ล้านดอลลาร์ต่อปี [T29 (งานวิจัย, Frontiers)] กรณีนี้แสดงว่าหน่วยงานไทย (รวม อปท.) ยอมรับแพลตฟอร์มกลางที่หน่วยงานอื่นสร้างได้ ถ้าไม่ต้องลงทุนมากและใช้ช่องทางที่ประชาชนมีอยู่แล้ว (LINE)

---

## 4. CCTV

### 4.1 แนวปฏิบัติ PDPA
- **สคส. (PDPC) กำลังร่างแนวปฏิบัติ 6 เรื่อง** และจัดรับฟังความเห็นสาธารณะวันที่ 1-2 เม.ย. 2569 หนึ่งในนั้นคือการใช้ **CCTV และระบบควบคุมการเข้าออก** ในหมู่บ้านจัดสรรและคอนโด ครอบคลุมการจัดการผู้มาเยือน ไบโอเมตริกซ์ การอ่านป้ายทะเบียน และพอร์ทัลผู้อยู่อาศัย ร่าง ROPA ก็ใช้ CCTV เป็นตัวอย่าง แนวปฏิบัติไม่มีผลเป็นกฎหมาย แต่จะมีผลต่อการตรวจและการบังคับใช้ [T30 (ไม่ใช่แหล่งทางการ, Tilleke & Gibbins)] **ยังไม่พบฉบับประกาศใช้ (ไม่ยืนยัน)**
- ในทางปฏิบัติ องค์กรไทยติดประกาศความเป็นส่วนตัว (privacy notice) สำหรับ CCTV โดยอ้างฐานหน้าที่ตามกฎหมาย ประโยชน์โดยชอบด้วยกฎหมาย และการป้องกันอันตรายต่อชีวิต/ร่างกาย เช่น TCEB [T31 (เอกสารองค์การมหาชน)]
- กสทช. บุกยึดกล้อง CCTV ผิดกฎหมาย 6,606 ชุด (ก.พ. 2569) เพราะขายโดยไม่ได้รับอนุญาตความถี่และไม่ผ่านมาตรฐาน มีประเด็นความเสี่ยงด้านความเป็นส่วนตัวด้วย [T32 (ไม่ใช่แหล่งทางการ, The Nation)] ถ้า ThaiOne รับภาพจากกล้องของประชาชน ต้องคำนึงเรื่องกล้องที่ไม่ได้มาตรฐานด้วย

### 4.2 ภาพกล้องสาธารณะ
- **กรมทางหลวง** มีหน้าเว็บมือถือให้เลือกดูกล้องบนทางหลวงทั่วประเทศ (highwaytraffic.go.th) แต่ตอนตรวจ หลายกล้องแสดงว่าอัปเดตล่าสุด "2,842 วันที่แล้ว" (ราว 7-8 ปี) แปลว่าหลายตัวเลิกทำงานแล้ว ไม่พบเงื่อนไขการนำภาพไปใช้ต่อ (ไม่ยืนยัน) [T33 (highwaytraffic.go.th)]
- **iTIC / Longdo Traffic** ให้ข้อมูลจราจรเรียลไทม์และแผนที่ (มูลนิธิ iTIC) [T34 (App Store)] ไม่ได้ตรวจเงื่อนไขการใช้ภาพกล้อง (ไม่ยืนยัน)
- กล้องจราจร กทม. ถูกรวบรวมไว้บนเว็บ webcam ต่างประเทศ [T35 (ไม่ใช่แหล่งทางการ)] แต่ไม่พบ API หรือเงื่อนไขทางการของ กทม. (ไม่ยืนยัน)

### 4.3 กล้องจากชุมชน/ประชาชน
- **ไม่พบโครงการทางการของ สตช. ที่ให้ประชาชนลงทะเบียนกล้องส่วนตัวเข้าเครือข่าย (ไม่ยืนยัน)** พบงานศึกษาการติด CCTV ในชุมชนคลองเตย (จุฬาฯ) [T36] และงานวิจัยเรื่องระบบเฝ้าระวังอัจฉริยะใน "smart safety zone" ของตำรวจ [T37 (งานวิจัย)]

### 4.4 การจดจำใบหน้าและการเฝ้าระวังมวลชน
- ม.ค. 2568 ตำรวจท่องเที่ยวลงนามสัญญา 5 ปีกับ Gorilla Technology ทำระบบวิเคราะห์วิดีโอด้วย AI ในเมืองท่องเที่ยว ระบบจดจำใบหน้าเทียบกับฐานข้อมูลบุคคลที่ถูกออกหมายจับระหว่างประเทศ อ่านป้ายทะเบียน และวัดความหนาแน่นฝูงชน [T38 (ไม่ใช่แหล่งทางการ, Biometric Update)]
- นักวิจารณ์ชี้ว่าไทยขาดกลไกกฎหมายป้องกันการใช้ข้อมูลใบหน้าในทางที่ผิด และกังวลเรื่องการเฝ้าระวังเกินขอบเขต [T39 (ไม่ใช่แหล่งทางการ)], [T40 (ไม่ใช่แหล่งทางการ, บทความความเห็น)]
- **ร่าง พ.ร.บ.AI** (ETDA เผยแพร่ 2 ก.ค. 2569 ตาม Legal500 ส่วนไฟล์ 06 ระบุ 9 ก.ค. 2569): รายการ AI ต้องห้ามที่ระบุไว้มีแค่ การชักจูงพฤติกรรมด้วยเทคนิคแฝง (subliminal) และการเลือกปฏิบัติวงกว้างจากข้อมูลที่ไม่เกี่ยวข้อง ส่วนประเภทอื่นให้คณะกรรมการประกาศภายหลัง **ร่างไม่ได้ห้ามการจดจำใบหน้าแบบเรียลไทม์ในที่สาธารณะโดยตรง** ต่างจาก EU AI Act ประเด็นอื่นในร่าง [T41 (ไม่ใช่แหล่งทางการ, Legal500/Tilleke)]:
  - AI ความเสี่ยงสูงต้องกำหนดด้วย พ.ร.ฎ. (ความมั่นคง สุขภาพ คมนาคม สาธารณูปโภค ฯลฯ)
  - ผู้นำ AI ไปใช้ต้องเก็บ log อย่างน้อย 6 เดือน
  - คณะกรรมการกำหนด "ธุรกิจ AI ที่ควบคุมด้วยสัญญา" สำหรับบริการให้รัฐหรือโครงสร้างพื้นฐานสำคัญได้ และสั่งให้ประมวลผลข้อมูลในไทยได้
  - ความรับผิดเป็นแบบเคร่งครัด (strict liability) และค่าปรับทางปกครอง 1-5 ล้านบาท
- **ข้อควรระวัง (ไม่ยืนยัน ควรปรึกษานักกฎหมาย)**: ภาพใบหน้าที่ใช้ระบุตัวบุคคลเป็นข้อมูลชีวภาพ ซึ่งเป็นข้อมูลอ่อนไหวตาม PDPA ม.26 เอกชนที่วิเคราะห์ใบหน้าจากกล้องสาธารณะจึงเสี่ยงสูง ขณะที่ข้อยกเว้นของ PDPA สำหรับงานความมั่นคง/กระบวนการยุติธรรมของรัฐ ไม่ครอบคลุมเอกชนที่ทำแทน

---

## 5. IoT / ประชาชนร่วมส่งข้อมูล และรางวัล

- **depa Smart City**: มีพื้นที่เมืองอัจฉริยะ 37 แห่งใน 25 จังหวัด และเขตส่งเสริม 173 แห่ง มูลค่าลงทุนรวมมากกว่า 11,900 ล้านบาท ครอบคลุมประชากรมากกว่า 9 ล้านคน และตั้งเป้า 105 เมืองภายในปี 2570 [T42 (ไม่ใช่แหล่งทางการ, Messe Frankfurt อ้าง depa)] คณะกรรมการดิจิทัลฯ ต่ออายุตราเมืองอัจฉริยะให้ 8 เมือง (ราว มิ.ย. 2569) [T43 (ไม่ใช่แหล่งทางการ, Thairath)] งานวิจัยใช้ชุดข้อมูลมาตรฐานใน 7 ด้านกับเมืองอัจฉริยะที่ได้รับรอง 36 เมือง [T44 (งานวิจัย MDPI)] ไม่พบโปรแกรมเซนเซอร์ที่ให้ประชาชนติดตั้งเองภายใต้ depa (ไม่ยืนยัน)
- **DustBoy (มช.)** เป็นเซนเซอร์ PM2.5 ราคาถูกที่ใช้กว้างขวางในไทย งานวิจัยชี้ว่าต้องปรับเทียบให้สอดคล้องมาตรฐาน US EPA [T45 (งานวิจัย MDPI 2568)] ปี 2566 มีเซนเซอร์ราคาถูกติดตั้งในไทยแล้วมากกว่า 1,500 ตัว [T46 (งานวิจัย MDPI)]
- **Sensor for All**: ไม่พบข้อมูลในรอบนี้ (ไม่ยืนยัน)
- **ตัวอย่างประชาชนร่วมส่งข้อมูล**: Traffy Fondue (ดูข้อ 3) เป็นการส่งข้อมูลโดยไม่มีรางวัลเป็นเงิน **ไม่พบตัวอย่างในไทยที่จ่ายแต้มหรือโทเคนให้ประชาชนที่ส่งข้อมูลเซนเซอร์หรือกล้องให้รัฐ (ไม่ยืนยัน)**
- **ประเด็นกฎหมายของการจ่ายแต้ม (ไม่ยืนยัน ควรปรึกษานักกฎหมาย)**:
  - ธปท. นิยาม e-Money ว่าเป็นมูลค่าที่ผู้ใช้ **จ่ายเงินล่วงหน้า** ให้ผู้ให้บริการ เพื่อนำไปใช้ซื้อสินค้าและบริการแทนเงินสด และกิจการนี้ต้องได้รับอนุญาตตาม พ.ร.บ.ระบบการชำระเงิน พ.ศ. 2560 [T47 (bot.or.th)] แต้มที่แจกฟรีโดยไม่มีการจ่ายเงินล่วงหน้าอาจไม่เข้านิยามนี้ แต่ถ้าให้ผู้ใช้เติมเงินหรือโอนแต้มให้คนอื่นได้ ก็อาจเข้าข่าย
  - แต้มที่เป็นโทเคนบนบล็อกเชนหรือแลกเป็นเงินได้ อาจเข้าข่าย พ.ร.ก.สินทรัพย์ดิจิทัล พ.ศ. 2561 (ไม่ได้ตรวจในรอบนี้)
  - ผู้ที่ส่งภาพจากกล้องให้ ThaiOne จะมีสถานะเป็นผู้ควบคุมข้อมูลส่วนบุคคลของคนที่อยู่ในภาพเอง และรางวัลอาจจูงใจให้ติดกล้องหันออกที่สาธารณะเกินจำเป็น

---

## 6. โมเดลธุรกิจของตัวกลางข้อมูล / GovTech

| ประเทศ/ระบบ | โมเดลรายได้ | แหล่ง |
|---|---|---|
| **Singpass Myinfo (สิงคโปร์)** | ใช้แบบ freemium คือฟรี 5,000 ธุรกรรม Myinfo ที่สำเร็จต่อเดือนต่อเลขนิติบุคคล (UEN) ส่วนที่เกินคิดเงินต่อธุรกรรม | [T48 (singpass.gov.sg)] |
| Singpass Login (เอกชน) | ฟรี 50,000 ธุรกรรมต่อเดือน Myinfo Plus ไม่มีโควตาฟรี และกติกาบังคับให้มีช่องทางสำรองที่ไม่ใช่ Singpass | [T49 (ไม่ใช่แหล่งทางการ, Didit)] |
| Myinfo Business | ตอนนี้ให้ใช้ฟรี | [T50 (singpass.gov.sg)] |
| Corppass (หน่วยงานรัฐ) | ยกเลิกค่า login สำหรับหน่วยงานรัฐตั้งแต่ 1 ต.ค. 2569 ส่วนค่า Myinfo, Singpass Login และ Face Verification ไม่เปลี่ยน | [T51 (singpass.gov.sg)] |
| **GOV.UK Pay** | หน่วยงานใช้ฟรี จ่ายแค่ค่าธรรมเนียมธุรกรรมให้ผู้ให้บริการชำระเงิน (PSP) | [T52 (payments.service.gov.uk)] |
| **GOV.UK Notify** | ส่งอีเมลฟรี ไม่มีค่ารายเดือน ค่าติดตั้ง หรือค่าจัดซื้อจัดจ้าง จ่ายเฉพาะ SMS ที่เกินโควตาฟรีและจดหมาย | [T53 (notifications.service.gov.uk)] |
| **DigiLocker / API Setu (อินเดีย)** | ไม่มีตารางค่าธรรมเนียม sandbox หรือระยะเวลา onboarding เผยแพร่ แต่มีบริษัทเอกชนเป็นตัวกลางขายต่อ เช่น **Setu** ที่ขาย API ดึงเอกสารจาก DigiLocker (ตามความยินยอมผู้ใช้) ให้ธุรกิจ | [T54 (ไม่ใช่แหล่งทางการ, Didit)], [T55 (setu.co, บริษัทเอกชน)] |
| Estonia X-Road | ดูไฟล์ 06 (ใช้ได้ทั้งรัฐและเอกชน ทำข้อตกลงรายกรณี) ไม่ได้หาข้อมูลค่าธรรมเนียมเพิ่ม | ไฟล์ 06 |

**ตัวอย่างในไทย**
- **NDID**: ค่าธรรมเนียมต่อธุรกรรมไม่มีเผยแพร่ (ไม่ยืนยัน) [T18]
- **เป๋าตัง (กรุงไทย)** เป็นช่องทางหลักของรัฐที่ใช้เป็น G-Wallet:
  - โครงการ "ไทยช่วยไทยพลัส" 60/40 เริ่ม 1 มิ.ย. 2569 รัฐจ่าย 60% ไม่เกิน 200 บาทต่อวัน ผู้มีสิทธิราว 30 ล้านคน ประชาชนเติมเงินเข้า G-Wallet แล้วสแกนจ่ายที่ร้านค้าซึ่งใช้แอป "ถุงเงิน" [T56 (ไม่ใช่แหล่งทางการ, Thairath อ้างโฆษกรัฐบาล)]
  - ลงทะเบียนบัตรสวัสดิการแห่งรัฐปี 2569 มีผู้สมัคร 18.82 ล้านคน ผ่านเกณฑ์ 9.51 ล้านคน ยืนยันตัวตนผ่านเป๋าตัง [T57 (ไม่ใช่แหล่งทางการ, Thairath)]
  - **ไม่พบข้อมูลว่ารัฐจ่ายค่าบริการให้กรุงไทยเท่าไรหรือด้วยสัญญาแบบใด (ไม่ยืนยัน)**
- **Biz Portal**: ไม่พบโมเดลค่าธรรมเนียม (ไม่ยืนยัน)
- **ข้อสังเกต**: ต่างประเทศเก็บเงินจาก **เอกชนที่ขอใช้ข้อมูล** ตามจำนวนธุรกรรม และมีโควตาฟรี ส่วน **หน่วยงานรัฐใช้ฟรี** และมีแนวโน้มยกเลิกค่าใช้จ่ายของรัฐด้วย ประชาชนไม่ต้องจ่าย กรณี Setu ในอินเดียเป็นตัวอย่างที่ใกล้ ThaiOne ที่สุด คือเอกชนเป็นตัวกลางรวม API ของรัฐแล้วขายให้ธุรกิจ

---

## 7. ตู้บริการสำหรับคนที่ใช้ดิจิทัลไม่ได้

### 7.1 ตัวเลขผู้สูงอายุและความเหลื่อมล้ำดิจิทัล
- ผู้สูงอายุ 13.45 ล้านคน (20.38% ของประชากร) คาดว่าปี 2576 จะเป็น 18.38 ล้านคน (28%) [T58 (สไลด์ พม. ที่ UNESCAP ไม่ระบุปีของตัวเลข)] อีกแหล่งระบุ 14 ล้านคน (20%) ปี 2567 [T59 (JILPT ญี่ปุ่น)]
- **สำนักงานสถิติแห่งชาติ** (สำรวจไตรมาส 4 ปี 2566): คนอายุ 6 ปีขึ้นไปใช้อินเทอร์เน็ต 89.5% ใช้มือถือ 95.5% ครัวเรือนต่ออินเทอร์เน็ต 91.6% (ภาคเหนือต่ำสุด 85.7%) [T60 (ไม่ใช่แหล่งทางการ, The Nation อ้าง สสช.)] **ไม่ได้ตัวเลขแยกกลุ่มอายุ 60+ จาก สสช. ในรอบนี้ (ไม่ยืนยัน)**
- งานวิจัยที่วิเคราะห์ข้อมูลระดับประเทศพบว่าผู้สูงอายุไทยใช้อินเทอร์เน็ตเพื่อเรื่องสุขภาพเพียงราว 10.83% [T61 (งานวิจัย MDPI 2567)]
- งานวิจัยปี 2569 เรียกไทยว่าเศรษฐกิจดิจิทัล "เกือบอิ่มตัว" ปัญหาหลักจึงเป็นทักษะและแรงจูงใจหลังมีอุปกรณ์แล้ว ในกลุ่มผู้สูงอายุที่ไม่ใช้ การศึกษา การมีงานทำ และการมีสมาร์ตโฟน สัมพันธ์กับอุปสรรคด้านทักษะ [T62 (งานวิจัย MDPI)]

### 7.2 ตู้บริการรัฐที่มีอยู่/เคยมี
- **Government Smart Kiosk** (สรอ./DGA): ปี 2560 รองนายกฯ ตรวจตู้ที่ห้างบิ๊กซี ภูเก็ต [T63 (ไม่ใช่แหล่งทางการ, The Phuket News)] ไม่พบหลักฐานว่าตู้ยังเปิดให้บริการปี 2569 (ไม่ยืนยัน)
- **ตู้ห่วงใย สปสช.** (ข้อ 1.1) เป็นตู้รัฐล่าสุดที่ตั้งในชุมชน
- **ตู้ของ DLT (ต่อภาษีรถ/ใบขับขี่) และตู้ลงทะเบียน ThaID ที่อำเภอ**: ไม่พบแหล่งยืนยันในรอบนี้ (ไม่ยืนยัน) การต่อใบขับขี่ยังต้องไปที่สำนักงาน (ดูไฟล์ 02 ของ onegov)
- **Health Link** ให้สมัครที่โรงพยาบาลได้ [T8] แสดงว่ารัฐยังคงช่องทางที่มีเจ้าหน้าที่ไว้สำหรับคนที่ไม่ใช้แอป

### 7.3 บทเรียน
1. ตู้ที่ไม่มีเจ้าของดูแลต่อเนื่องจะเสื่อม เช่น กล้องกรมทางหลวงที่ค้างภาพเก่าหลายปี [T33] และ Smart Kiosk ปี 2560 ที่หาร่องรอยปัจจุบันไม่พบ [T63]
2. ตู้ที่ได้ผลผูกกับบริการที่มีงบจ่ายต่อครั้ง (ตู้ห่วงใยเบิกจากกองทุนบัตรทอง) และตั้งในที่ที่คนเดินผ่านอยู่แล้ว (ชุมชน สถานีรถไฟ) [T1]
3. Singpass บังคับให้มีช่องทางสำรองที่ไม่ใช่ดิจิทัล [T49] ส่วน ETDA กำลังทำกลไกให้ผู้ดูแลทำแทนผู้สูงอายุได้ [T16] ตู้ของ ThaiOne จึงควรรองรับ "ผู้ช่วยทำแทน" ที่ยืนยันตัวตนถูกต้อง

---

## ข้อสรุปสำหรับแผน ThaiOne

- **ทำได้ทันที**: ใช้ AI ตอบคำถามและนำทางหลายภาษา (รวมชาวต่างชาติ) ร่วมกับตู้แบบมีเจ้าหน้าที่ช่วยในชุมชน ตู้ช่วยกรอกฟอร์มแล้วส่ง deep link หรือ QR ไปยังทางรัฐ เป๋าตัง หรือ Health Link ให้ประชาชนยืนยันตัวตนเอง ThaiOne ไม่ต้องถือ credential หรือข้อมูลสุขภาพเอง
- **ทำได้ทันที**: ใช้ NDID ยืนยันตัวตนคนไทยสำหรับลูกค้าเอกชน เพราะเป็น Digital ID ที่เอกชนใช้ได้จริงแล้ว (Wise เป็นตัวอย่าง) ส่วนชาวต่างชาติยังต้องใช้พาสปอร์ตและ eKYC ของผู้ให้บริการไปก่อน จนกว่าโครงการของ ETDA กับ ตม. จะพร้อม
- **ต้องมีพันธมิตร**: ตู้ตรวจสุขภาพที่ส่งผลให้แพทย์ ต้องร่วมกับ สปสช. หรือโรงพยาบาลหรือผู้ให้บริการ telemedicine ที่ขึ้นทะเบียน (แบบตู้ห่วงใย) และต้องเชื่อม Health Link ผ่านสถานพยาบาล ThaiOne ไม่ควรเป็นผู้ส่งข้อมูลเข้า HIS เอง ส่วนมาตรฐานข้อมูลให้เตรียมตาม draft TH Core FHIR
- **ต้องมีพันธมิตร**: ต่ออายุประกันออนไลน์ต้องผ่านบริษัทประกันหรือโบรกเกอร์ที่ได้ใบอนุญาต และควรติดตามระบบ Open Insurance ของ คปภ. ซึ่งใช้ความยินยอมและการยืนยันตัวตนมาตรฐานเดียวกัน
- **ต้องมีพันธมิตร**: ทำหน้าที่เป็น "ชั้น AI" หรือตู้ให้รัฐ (DGA, อปท.) โดยใช้ Platforms Code และใช้โมเดลแบบ Traffy Fondue ที่หน่วยงานรับไปใช้ได้ง่ายและต้นทุนต่ำ รายได้ควรมาจากเอกชนที่ใช้ข้อมูลหรือบริการ (คิดต่อธุรกรรม มีโควตาฟรีแบบ Myinfo) ไม่ใช่จากประชาชน
- **ระวัง/รอ**: ThaID สำหรับเอกชน ยังไม่มีเงื่อนไขทางการ ห้ามวางแผนธุรกิจโดยพึ่ง ThaID เป็นแกน
- **ไม่ควรทำ**: วิเคราะห์ใบหน้าหรือติดตามบุคคลจาก CCTV สาธารณะหรือกล้องที่ประชาชนส่งมา และไม่ควรจ่ายแต้มแลกภาพกล้อง เพราะเสี่ยงทั้ง PDPA (ข้อมูลชีวภาพ) ร่าง พ.ร.บ.AI (ความรับผิดเคร่งครัด) และความไว้วางใจของประชาชน ถ้าจะใช้กล้อง ให้ใช้เฉพาะข้อมูลที่ไม่ระบุตัวบุคคล (เช่น สภาพจราจร น้ำท่วม) จากกล้องรัฐที่มีเงื่อนไขชัด
- **ทำได้แบบนำร่อง**: ให้ประชาชนส่งข้อมูลเซนเซอร์สิ่งแวดล้อม (PM2.5 แบบ DustBoy หรือระดับน้ำ) และรายงานปัญหาแบบ Traffy ถ้าจะให้รางวัล ใช้แต้มที่แจกฟรี โอนไม่ได้ และแลกเป็นเงินไม่ได้ เพื่อเลี่ยงการเข้าข่าย e-Money หรือสินทรัพย์ดิจิทัล ต้องให้นักกฎหมายตรวจก่อน

## สิ่งที่ยังไม่ทราบ

- สเปกการเชื่อมต่อของตู้ห่วงใย สปสช. กับ HIS/Health Link และจำนวนตู้ที่ใช้งานจริงในปี 2569
- เงื่อนไขให้หน่วยงานที่ไม่ใช่สถานพยาบาลเชื่อม Health Link และสถานะทางการของ FHIR TH Core รวมถึงความคืบหน้าร่าง พ.ร.บ.สุขภาพดิจิทัล
- ประกาศทางการปี 2568-2569 เรื่อง ThaID สำหรับเอกชน เงื่อนไข และค่าธรรมเนียม
- ค่าธรรมเนียมต่อธุรกรรมและเงื่อนไขสมาชิกของ NDID
- กฎ คปภ. เรื่องวิธียืนยันตัวตนสำหรับการต่ออายุกรมธรรม์ออนไลน์ และบทบาท NDID/ThaID ใน Open Insurance
- DGA มีเครื่องมือสร้างฟอร์มหรือ e-Service แบบ low-code ให้หน่วยงานหรือไม่ และขั้นตอน onboarding เข้าทางรัฐ
- ฉบับประกาศใช้ของแนวปฏิบัติ CCTV ของ สคส. และเงื่อนไขการใช้ภาพจากกล้อง กทม. กรมทางหลวง และ iTIC
- มีโครงการลงทะเบียนกล้องชุมชนของตำรวจจริงหรือไม่
- รายละเอียด Sensor for All และตัวอย่างการให้แต้มหรือรางวัลแก่ประชาชนที่ส่งข้อมูลในไทย
- ตัวเลข สสช. การใช้อินเทอร์เน็ต/สมาร์ตโฟนของคนอายุ 60+ ล่าสุด และสถานะตู้ DLT ตู้ ThaID ที่อำเภอ และ Government Smart Kiosk
- สัญญาหรือค่าตอบแทนระหว่างรัฐกับกรุงไทยสำหรับเป๋าตัง

---

## แหล่งอ้างอิง

- [T1] The Nation — NHSO unveils first 'Care Box' in Bangkok (ไม่ใช่แหล่งทางการ): https://www.nationthailand.com/health-wellness/40043399
- [T2] Preprints.org — Pharmacy Service Integration into the UCS in Thailand (ไม่ใช่แหล่งทางการ): https://www.preprints.org/manuscript/202602.1514
- [T3] Lexology — Telemedicine and Medical Insurance (ไม่ใช่แหล่งทางการ): https://www.lexology.com/library/detail.aspx?g=a8254d98-bd08-4042-8fab-b24a9aa53b53
- [T4] MDPI Sensors — Non-Invasive Sensors Integration for NCDs with AIoT Based Telemedicine System: https://www.mdpi.com/1424-8220/24/14/4431
- [T5] Bangkok Hospital — Smart Services: https://www.bangkokhospital.com/en/bangkok/content/smart-services
- [T6] The Nation — Asthma Smart Kiosk (ไม่ใช่แหล่งทางการ): https://www.nationthailand.com/blogs/life/health-wellness/40036828
- [T7] Google Play — 7-Eleven TH: https://play.google.com/store/apps/details?hl=en_IN&id=asuk.com.android.app
- [T8] Health Link (สถาบันข้อมูลขนาดใหญ่): https://healthlink.go.th/
- [T9] thailand.go.th — Health Link และ MOPH Cloud ครอบคลุม 400 สถานพยาบาล: https://www.thailand.go.th/issue-focus-detail/-----------health-link--moph-cloud---400-?hl=de
- [T10] Healthcare IT News — Thailand moves to unify national health data systems (ไม่ใช่แหล่งทางการ): https://www.healthcareitnews.com/news/asia/thailand-moves-unify-national-health-data-systems
- [T11] The Digital Health Fix (Substack) — National Health Clouds (ไม่ใช่แหล่งทางการ): https://thedigitalhealthfix.substack.com/p/oura-xr-and-national-health-clouds
- [T12] SIL-TH — FHIR Implementation Guides (ไม่ใช่แหล่งทางการ): https://fhir-ig.sil-th.org/
- [T13] Baker McKenzie — OIC Updates Insurer Data Protection Guidelines (ไม่ใช่แหล่งทางการ): https://www.bakermckenzie.com/en/insight/publications/2026/05/thailand-oic-updates-insurer-data-protection-guidelines
- [T14] Google Play — ThaID: https://play.google.com/store/apps/details?hl=en_US&id=th.go.dopa.bora.dims.ddopa ; Aptoide: https://thaid.es.aptoide.com/app
- [T15] The Beat Asia — ThaID App Rolled Out (ไม่ใช่แหล่งทางการ): https://thebeat.asia/bangkok/digital/apps/thaid-app-rolled-out-to-facilitate-seamless-digital-identity-verification
- [T16] Biometric Update — Thailand positions digital ID as backbone for digital economy (ไม่ใช่แหล่งทางการ): https://www.biometricupdate.com/202606/thailand-positions-digital-id-as-backbone-for-digital-economy
- [T17] Wise Help — How to verify your identity in Thailand with NDID: https://wise.com/help/articles/4MKWQbrNjumjWOKRu9FsPi/how-to-verify-your-identity-in-thailand-with-ndid
- [T18] Didit — NDID Thailand guide (ไม่ใช่แหล่งทางการ): https://didit.me/blog/ndid-thailand/
- [T19] Baker McKenzie — Digitalization in Insurance Guide: Thailand (ไม่ใช่แหล่งทางการ): https://resourcehub.bakermckenzie.com/en/resources/asia-pacific-insurance/asia-pacific/thailand/topics/digitalization-in-insurance-guide
- [T20] Prudential Thailand — eKYC Identity Verification Service: https://www.prudential.co.th/en/services-and-claims/policy-services/ekyc/
- [T21] ก.ล.ต. — Public hearing on proposed amendments to e-KYC Guidelines: https://www.sec.or.th/Documents/PHS/Main/580/hearing-37-2562-en.pdf
- [T22] ธปท. — ประกาศ สนช. 1/2563 KYC for e-Money (คำแปลไม่เป็นทางการ): https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2563/EngPDF/25630117.pdf
- [T23] Asia Insurance Review — Regulator launches the Open Insurance system (ไม่ใช่แหล่งทางการ): https://asiainsurancereview.com/News/View-NewsLetter-Article/id/97617/Type/eDaily/Thailand-Regulator-launches-the-Open-Insurance-system
- [T24] Khaosod English (sponsored) — AIS online ID self-verification, NDID standard (ไม่ใช่แหล่งทางการ): https://www.khaosodenglish.com/sponsored/2020/12/09/ais-supports-digital-economy-with-launch-of-online-id-self-verification-service-first-network-to-apply-ndid-standard-for-convenience-and-confidence-in-security-partnering-with-kiatnakin-phatra-to-allo/
- [T25] CXPA — DGA Platforms Code case (ไม่ใช่แหล่งทางการ): https://cxpaglobal.org/storage/app/media/DGA.pdf
- [T26] OECD — Open and Connected Government Review of Thailand: https://www.oecd.org/en/publications/open-and-connected-government-review-of-thailand_e1593a0c-en/full-report/component-9.html
- [T27] The Nation — BMA at SITE 2025 / Traffy 1 million reports (ไม่ใช่แหล่งทางการ): https://www.nationthailand.com/thailand/bangkok/40052264
- [T28] Thairath English — Traffy Fondue 1.3 million issues (ไม่ใช่แหล่งทางการ): https://en.thairath.co.th/news/politic/2942284
- [T29] Frontiers in Sustainable Cities — Traffy Fondue: a smart city citizen engagement: https://www.frontiersin.org/journals/sustainable-cities/articles/10.3389/frsc.2025.1491621/full
- [T30] Legal500 / Tilleke & Gibbins — Thailand's Public Consultation On Proposed PDPA Guidelines (ไม่ใช่แหล่งทางการ): https://www.legal500.com/intelligence/thailand/privacy/thailands-public-consultation-on-proposed-pdpa-guidelines-key-updates
- [T31] TCEB — Privacy Notice for CCTV: https://prodtceb.reveri.app/wp-content/uploads/2026/08/Privacy-Notice-for-CCTV-THA-Only.pdf
- [T32] The Nation — NBTC seizes 6,000+ illegal CCTV cameras (ไม่ใช่แหล่งทางการ): https://www.nationthailand.com/blogs/news/general/40062491
- [T33] กรมทางหลวง — BHS Traffic for Mobile (CCTV): https://www.highwaytraffic.go.th/DOHMobile/Modules/CCTV2.aspx
- [T34] App Store — Longdo Traffic (iTIC): https://apps.apple.com/us/app/longdo-traffic/id391777699
- [T35] Worldcam — Bangkok CCTV Traffic (ไม่ใช่แหล่งทางการ): https://worldcam.eu/webcams/asia/thailand/14097-bangkok-cctv-traffic
- [T36] จุฬาฯ — Applying Technology in a Bangkok Slum: CCTV Systems for Khlong Toei: https://bsac.chem.sc.chula.ac.th/wp-content/uploads/2024/03/2013_4_CCTV.pdf
- [T37] IARAS — intelligent surveillance / smart safety zones (งานวิจัย): https://iaras.org/iaras/filedownloads/ijcsr/2024/011-0002(2024).pdf
- [T38] Biometric Update — Thailand rolling out AI surveillance system (ไม่ใช่แหล่งทางการ): https://www.biometricupdate.com/202501/thailand-rolling-out-ai-surveillance-system-after-high-profile-kidnapping-of-chinese-actor
- [T39] Facia — Thailand AI police robot with facial recognition (ไม่ใช่แหล่งทางการ): https://facia.ai/news/thailand-introduces-ai-police-robot-with-facial-recognition/
- [T40] Context (Thomson Reuters Foundation) — In Thailand, AI is a tool for surveillance (ไม่ใช่แหล่งทางการ, บทความความเห็น): https://www.context.news/ai/opinion/in-thailand-ai-is-a-tool-for-surveillance-and-stifling-dissent
- [T41] Legal500 — Thailand Releases New Draft Artificial Intelligence Act (ไม่ใช่แหล่งทางการ): https://www.legal500.com/intelligence/thailand/media-telecoms-it-entertainment/thailand-releases-new-draft-artificial-intelligence-act
- [T42] Messe Frankfurt / Secutech Thailand — depa Smart City figures (ไม่ใช่แหล่งทางการ): https://secutechthailand.tw.messefrankfurt.com/bangkok/en/facts-figures/Major_projects/thailand-plans-37-billion-smart-city-to-support-industrial-hub1.html
- [T43] Thairath English — DE Board renews Smart City designation for eight cities (ไม่ใช่แหล่งทางการ): https://en.thairath.co.th/news/governmentpolicy/2943173
- [T44] MDPI Smart Cities — Prioritizing Core Data Sets for Smart City Governance: https://www.mdpi.com/2624-6511/9/1/15
- [T45] MDPI Atmosphere — Precision and Accuracy Analysis of PM2.5 Light-Scattering Sensor (DustBoy): https://www.mdpi.com/2073-4433/16/1/76
- [T46] MDPI Atmosphere — Seasonal Field Calibration of Low-Cost PM2.5 Sensors in Thailand: https://www.mdpi.com/2073-4433/14/3/496
- [T47] ธปท. — ประกาศ สนช. 7/2561 การประกอบธุรกิจบริการเงินอิเล็กทรอนิกส์ (คำแปลไม่เป็นทางการ): https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2561/EngPDF/25610089.pdf
- [T48] Singpass Partner Support — Pricing Model FAQ for Private Organisations: https://partnersupport.singpass.gov.sg/hc/en-sg/articles/34880999253145-Singpass-Pricing-Model-and-Service-Level-Subscription-FAQ-for-Private-Organisations
- [T49] Didit — Singpass Myinfo integration (ไม่ใช่แหล่งทางการ): https://didit.me/de/blog/singpass-myinfo-integration-de/
- [T50] Singpass Partner Support — Charges for Myinfo Business: https://partnersupport.singpass.gov.sg/hc/en-sg/articles/56092157815449-What-are-the-charges-for-using-Myinfo-Business
- [T51] Singpass Partner Support — Corppass Login Charges Removed for Public Sector Agencies from 1 Oct 2026: https://partnersupport.singpass.gov.sg/hc/en-sg/articles/62605393167129-Corppass-Login-Charges-Removed-for-Public-Sector-Agencies-from-1-Oct-2026
- [T52] GOV.UK Pay — Cost benefits of Pay: https://www.payments.service.gov.uk/cost-benefits-of-pay/
- [T53] GOV.UK Notify — Pricing: https://www.notifications.service.gov.uk/pricing
- [T54] Didit — DigiLocker API requester access (ไม่ใช่แหล่งทางการ): https://didit.me/blog/digilocker-api/
- [T55] Setu — DigiLocker API (บริษัทเอกชน): https://setu.co/data/kyc/digilocker/
- [T56] Thairath English — Thai Help Thai Plus 60/40 via Pao Tang (ไม่ใช่แหล่งทางการ): https://en.thairath.co.th/news/politic/2936480 ; https://en.thairath.co.th/news/society/2935146
- [T57] Thairath English — State Welfare Card 2026 results via Paotang (ไม่ใช่แหล่งทางการ): https://en.thairath.co.th/news/society/2946811
- [T58] กระทรวงการพัฒนาสังคมฯ (สไลด์ที่ UNESCAP) — Care Economy: https://www.unescap.org/sites/default/d8files/event-documents/Session%201_Thapanee%20Indradat,%20Ministry%20of%20Social%20Development%20and%20Human%20Security.pdf
- [T59] JILPT — Aging Population and Employment in Thailand (2025): https://www.jil.go.jp/english/jli/documents/2025/055-06.pdf
- [T60] The Nation — High percentage of Thais ICT savvy (อ้าง สสช.) (ไม่ใช่แหล่งทางการ): https://www.nationthailand.com/thailand/general/40036030
- [T61] MDPI Informatics — Internet Use for Health-Related Purposes among Older People in Thailand: https://www.mdpi.com/2227-9709/11/3/55
- [T62] MDPI JTAER — Motivational and Capability Non-Adoption in Thailand's Near-Saturated Digital Economy: https://www.mdpi.com/0718-1876/21/7/199
- [T63] The Phuket News — Deputy PM pushes support for e-Gov in Phuket (Government Smart Kiosk) (ไม่ใช่แหล่งทางการ): https://www.thephuketnews.com/deputy-pm-pushes-support-for-e-gov-in-phuket-62526.php
