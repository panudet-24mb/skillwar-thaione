# ThaiOne image credits

ภาพทั้งหมดสร้างด้วย ChatGPT (GPT Image) ผ่าน Codex `$imagegen` · ไฟล์นี้และการนำภาพไปใช้ในหน้าเว็บทำโดย Kiro
WebP 640/1200 px ย่อจากต้นฉบับ 1536×1024

| File | Alt text (ไทย) | Alt text (English) | Credit |
| --- | --- | --- | --- |
| `hero-kiosk.jpg` | หญิงไทยสูงวัยพูดคุยกับตู้บริการ ThaiOne ในสำนักงานเขตที่สว่าง โดยมีญาติรุ่นลูกยืนอยู่ข้าง ๆ | An elderly Thai woman speaks to a ThaiOne kiosk in a bright district office with a younger relative beside her. | สร้างด้วย ChatGPT (GPT Image) |
| `kiosk-health.jpg` | ชายไทยวัยกลางคนวัดความดันโลหิตที่ตู้ตรวจสุขภาพ ThaiOne โดยมีพยาบาลคอยดูแล | A middle-aged Thai man uses a blood-pressure cuff at a ThaiOne health kiosk with a nurse nearby. | สร้างด้วย ChatGPT (GPT Image) |
| `people-phone.jpg` | หญิงไทยวัยหนุ่มสาวถือโทรศัพท์ที่แสดงรูปทรงสีพาสเทลในคาเฟ่ที่มีแสงแดดอบอุ่น | A young Thai woman holds a phone displaying pastel shapes in a sunny café. | สร้างด้วย ChatGPT (GPT Image) |
| `foreigner.jpg` | ชาวต่างชาติที่อาศัยในไทยถือถุงผ้าและใช้โทรศัพท์บนทางเท้าที่ร่มรื่นในกรุงเทพฯ โดยมีรถตุ๊กตุ๊กอยู่ด้านหลัง | A foreign resident with a tote bag checks her phone on a leafy Bangkok sidewalk with a tuk-tuk in the background. | สร้างด้วย ChatGPT (GPT Image) |
| `business.jpg` | ที่ปรึกษาประกันภัยชาวไทยพูดคุยกับลูกค้าที่โต๊ะในสำนักงานสว่าง พร้อมแท็บเล็ตที่แสดงรูปทรงสีพาสเทล | A Thai insurance advisor and customer discuss a tablet displaying pastel shapes at a bright office table. | สร้างด้วย ChatGPT (GPT Image) |
| `government.jpg` | เจ้าหน้าที่ชาวไทยสวมเสื้อเชิ้ตสีขาวตรวจสอบคำขอผ่านหน้าจอที่เคาน์เตอร์บริการสมัยใหม่ | A Thai officer in a plain white shirt reviews a request on a monitor at a modern service counter. | สร้างด้วย ChatGPT (GPT Image) |
| `city-iot.jpg` | ถนนในชุมชนกรุงเทพฯ ยามเย็น มีเซนเซอร์สิ่งแวดล้อมและกล้องสาธารณะบนเสาไฟ พร้อมผู้คนเดินและรถจักรยานยนต์สัญจร | A Bangkok neighbourhood street at golden hour has a lamp post with an environmental sensor and public camera, with pedestrians and passing motorbikes. | สร้างด้วย ChatGPT (GPT Image) |
| `rural-kiosk.jpg` | คู่สามีภรรยาชาวนาใช้ตู้บริการ ThaiOne ในศาลาชุมชนข้างทุ่งนา โดยมีอาสาสมัครช่วยแนะนำ | A farmer couple uses a ThaiOne kiosk with a volunteer's help in a rural community hall beside rice fields. | สร้างด้วย ChatGPT (GPT Image) |

## เสียงของน้องวัน

ไฟล์ใน `assets/voice/` สร้างด้วย ElevenLabs Text to Speech (โมเดล `eleven_v3`, เสียง Jessica ซึ่งเป็นเสียง premade) ผ่าน `tools/elevenlabs_tts.py`
บัญชีปัจจุบันเป็น free plan ต้องให้เครดิต ElevenLabs และใช้แบบไม่ใช่เชิงพาณิชย์ ก่อนใช้จริงควรอัปเกรดแผน
สร้างใหม่หลังแก้ข้อความในแชท: `python3 mockup/tools/elevenlabs_tts.py` (อ่าน key จาก `.env` ที่ไม่ขึ้น git)
