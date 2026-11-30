# cctv-ai

Service ที่ให้ AI core ของ ThaiOne ค้นกล้องสาธารณะในกรุงเทพฯ ดึงภาพล่าสุด และดูระดับน้ำจากสถานีวัดน้ำใกล้กล้อง เขียนด้วย Go โดยใช้แค่ standard library

## แหล่งข้อมูล

| แหล่ง | ได้อะไร | วิธีดึง |
|---|---|---|
| `bmatraffic` http://www.bmatraffic.com | กล้องจราจร กทม. ประมาณ 520 ตัว ภาพ JPEG ขนาดประมาณ 352×288 | รายชื่อกล้องอยู่ใน array `locations` ของ `index.aspx` ภาพดึงจาก `show.aspx?image=<id>` หลังเปิด `PlayVideo.aspx?ID=<id>` ด้วย session cookie และต้องส่ง Referer เป็น `index.aspx` (ถ้าไม่ส่ง เว็บจะตัดการเชื่อมต่อ) |
| `itic` https://traffic.longdo.com และ https://live.iticfoundation.org | กล้อง iTIC และกรมทางหลวงที่ยังถ่ายทอดสด 56 ตัว ในกรุงเทพฯ 20 ตัว ภาพสูงสุด 1280×720 | ทั้งสองเว็บใช้รายชื่อเดียวกันจาก `https://traffic.longdo.com/camera.json` ภาพนิ่งในรายชื่อชี้ไป IP ภายในจึงดึงไม่ได้ ภาพจึงตัดจาก HLS stream ด้วย `ffmpeg` (ใช้เวลา 10 ถึง 30 วินาทีต่อภาพ) กล้อง 83 ตัวที่ stream เป็นป้าย "ระงับการเผยแพร่ชั่วคราว" (`tempsus.m3u8`) ถูกตัดออก |
| `bmawater` https://weather.bangkok.go.th/water/ | สถานีวัดระดับน้ำ 311 จุด มีระดับน้ำ ระดับเตือนภัยและวิกฤต (เมตร) สถานะ และเวลาที่วัด | `POST /water/PageMap/GoogleMap` พร้อม `payload=TEST_DATA_GOES_HERE` แบบเดียวกับที่หน้าเว็บส่ง |

ยังไม่มีกล้องสดที่ถ่ายคลองหรือระดับน้ำในกรุงเทพฯ ให้ดึงได้ ได้แก่
- กล้องแม่น้ำเจ้าพระยาของสำนักการระบายน้ำ ถูกปิดไว้ในหน้าเว็บ
- กล้องริมน้ำใน thaiwater.net ใช้ไม่ได้: กล้องในกรุงเทพฯ และปริมณฑลเป็น Flash/RTMP ที่ปิดไปแล้ว หรือชื่อโดเมนเลิกใช้แล้ว ส่วนที่ยังใช้ได้ 10 ตัวเป็นเขื่อนของ กฟผ. ในต่างจังหวัด
- รูปในระบบ bmawaterflow เป็นรูปตอนติดตั้งสถานีปี 2568 ไม่ใช่ภาพสด

service จึงจับคู่สถานีวัดน้ำกับกล้องจราจรที่อยู่ใกล้ เพื่อให้เห็นว่าถนนข้างคลองมีน้ำท่วมหรือไม่

ยังไม่มีเว็บไหนประกาศเงื่อนไขการนำภาพหรือข้อมูลไปใช้ต่อ ต้องตรวจเงื่อนไขก่อนเปิดให้ประชาชนใช้

## ภาพและความเป็นส่วนตัว

- ค่าเริ่มต้นเก็บภาพต้นฉบับจากกล้อง (`CCTV_PRIVACY_BLOCK=0`) แต่ทุกภาพต้องเปิดเป็นรูปได้จริง หน้า error จะไม่ถูกเก็บเป็นภาพ
- ตั้ง `CCTV_PRIVACY_BLOCK` เป็น 2 ขึ้นไปเพื่อทำ mosaic ทั้งภาพก่อนเก็บ
- `PLAN.md` ข้อ 4 และ 5 กำหนดให้เบลอภาพที่ต้นทาง ถ้าจะเปิดให้ประชาชนใช้ ควรเปิด mosaic หรือเพิ่มการเบลอหน้าและป้ายทะเบียน
- ทุกคำขอภาพถูกบันทึกลง `data/audit.jsonl` (เวลา, ผู้เรียกจาก header `X-Caller`, กล้อง, ผลลัพธ์)
- คำตอบ `context` มี `notice` บอก AI core ว่าใช้ภาพเพื่อสรุปตัวเลขรวมเท่านั้น ห้ามระบุตัวบุคคลหรือป้ายทะเบียน

## เริ่มใช้

ต้องมี Go 1.27 ขึ้นไป และ `ffmpeg` สำหรับกล้อง iTIC (`brew install ffmpeg`)

```sh
cd services/cctv-ai
go build -o bin/cctv-ai ./cmd/cctv-ai

./bin/cctv-ai refresh                     # ดึงรายชื่อกล้องและสถานีวัดน้ำ
./bin/cctv-ai search สีลม                  # ค้นกล้อง
./bin/cctv-ai fetch 603 ITICM_BMAMI0102   # ดึงภาพแบบขนานและพิมพ์ path ของไฟล์
./bin/cctv-ai context 1037                # กล้อง + ภาพ + สถานีวัดน้ำใกล้ ๆ
./bin/cctv-ai water WL.SSB.03 0.3         # สถานีวัดน้ำ + ภาพจากกล้องในรัศมี 0.3 กม.
./bin/cctv-ai flood 1                     # ทุกสถานีที่ระดับเตือนภัยหรือวิกฤต + กล้องในรัศมี 1 กม.
./bin/cctv-ai tools                       # tool ในรูปแบบ OpenAI ที่ AI core ใช้
./bin/cctv-ai call search_cameras '{"q":"สีลม"}'   # เรียก tool แบบเดียวกับที่โมเดลเรียก
./bin/cctv-ai serve                       # เปิด API ที่ 127.0.0.1:8090
go test -race ./...
```

ไฟล์ภาพเก็บที่ `data/frames/<source>/<id>/<เวลา UTC>.jpg`

## หน้าแดชบอร์ด

เปิด `http://127.0.0.1:8090/` หลังรัน `./bin/cctv-ai serve`

- **การ์ดแยกตามแหล่ง:**
  - bmatraffic และ iTIC: จำนวนกล้อง, เวลาที่อัปเดตรายชื่อ, จำนวนครั้งที่ดึงภาพสำเร็จและล้มเหลว (จาก `data/audit.jsonl`) และข้อผิดพลาดล่าสุด
  - bmawater: จำนวนสถานีแยกตามระดับน้ำ
- **แหล่งที่ตรวจแล้วแต่ยังใช้ไม่ได้:** อยู่ในส่วนที่กดเปิดดูได้ บอกเหตุผลทีละแหล่ง
- **ตารางกล้อง:** กรองตามแหล่งและค้นด้วยชื่อหรือรหัสได้ ปุ่ม "ดูภาพ" ดึงภาพล่าสุดของกล้องตัวนั้น (กล้อง iTIC ใช้ 10 ถึง 30 วินาที)
- **ตารางระดับน้ำ:** เรียงจากวิกฤตลงมา กรองตามระดับและค้นด้วยชื่อคลอง เขต หรือรหัสได้

ถ้าตั้ง `CCTV_API_KEY` ไว้ หน้าเว็บจะขอ key ก่อนแสดงข้อมูล และเก็บ key ไว้ใน sessionStorage ของแท็บนั้นเท่านั้น ข้อมูลของหน้ามาจาก `GET /v1/sources`, `GET /v1/cameras` และ `GET /v1/dashboard/stations`

## ต่อกับ AI core (Qwen หรือ local LLM ตัวอื่น)

ตัวรันโมเดลในเครื่องที่นิยม คือ Ollama, LM Studio, vLLM และ llama.cpp server มี API แบบ OpenAI (`/v1/chat/completions`) ที่รองรับ tool calling ทุกตัว service นี้จึงคืน tool ในรูปแบบนั้น

1. `GET /v1/tools` คืน `tools` (รูปแบบ OpenAI ใส่ใน request ได้เลย) และ `system_prompt` ที่บอกโมเดลว่าใช้ tool อย่างไร ใส่ต่อท้าย system prompt ของ core
2. เมื่อโมเดลตอบเป็น `tool_calls` ให้ส่งแต่ละตัวมาที่ `POST /v1/tools/call` ด้วย body `{"name": "...", "arguments": "..."}` (`arguments` เป็น string หรือ object ก็ได้)
3. คำตอบมี
   - `content` ให้ใส่ใน message `role: "tool"` พร้อม `tool_call_id`
   - `images` ภาพจากกล้องเป็น `data:image/jpeg;base64,...` ย่อแล้วให้ด้านยาวไม่เกิน 768 px ให้ใส่ใน message `role: "user"` ถัดไปเป็น `image_url` เพราะ message ของ tool แนบภาพไม่ได้ตามรูปแบบ OpenAI
4. ส่งกลับให้โมเดลแล้ววนจนโมเดลตอบเป็นข้อความ

ปรับได้ใน body: `max_images` (ค่าเริ่มต้น 4, สูงสุด 8) และ `image_max_side` (ค่าเริ่มต้น 768) ภาพยิ่งเล็กโมเดลในเครื่องยิ่งตอบเร็ว

ตัวอย่างที่รันได้: `examples/qwen_agent.py` ใช้แค่ Python standard library

```sh
./bin/cctv-ai serve
LLM_BASE_URL=http://127.0.0.1:11434/v1 LLM_MODEL=<model tag> python3 examples/qwen_agent.py "แถวพระราม 9 รถติดหรือน้ำท่วมไหม"
```

ข้อควรรู้:
- โมเดลต้องเป็นรุ่นที่รับภาพได้ (vision) ถ้าไม่ใช่ จะได้แค่ข้อมูลกล้องและระดับน้ำที่เป็นข้อความ
- ถ้า core กับ cctv-ai อยู่คนละเครื่อง ให้รัน `CCTV_API_KEY=<key> ./bin/cctv-ai serve -addr 0.0.0.0:8090` แล้วฝั่ง core ส่ง `Authorization: Bearer <key>`
- ลองเรียก tool ด้วยมือได้: `./bin/cctv-ai tools` และ `./bin/cctv-ai call search_cameras '{"q":"สีลม"}'`

## แผนที่ 3 มิติ

เปิด `http://127.0.0.1:8090/map` เป็นแผนที่ประเทศไทยด้วย Three.js แบ่งตามจังหวัด
- จังหวัดยิ่งสูง ยิ่งมีกล้องและสถานีวัดน้ำมาก (ใช้ log scale เพราะกรุงเทพฯ มีข้อมูลมากกว่าจังหวัดอื่นมาก)
- แท่งสีฟ้าคือกล้อง กทม. แท่งสีม่วงคือกล้อง iTIC วงแหวนคือสถานีวัดน้ำตามสีระดับ สถานีที่ถึงระดับเตือนภัยหรือวิกฤตจะเต้นเป็นจังหวะ
- กดที่กล้องเพื่อดูภาพล่าสุดและสถานีวัดน้ำในรัศมี 2 กม. กดที่สถานีเพื่อดูระดับน้ำ
- หัวข้อด้านบนคำนวณจากข้อมูลจริงทุกครั้งที่เปิด

ทุกอย่างฝังอยู่ใน binary (`internal/api/static/`):
- `provinces.json` ขอบเขต 77 จังหวัด จาก geoBoundaries gbOpen THA ADM1 (© OpenStreetMap contributors, ODbL 1.0) ลดจุดด้วย `scripts/build_provinces.py`
- `vendor/` Three.js 0.187.0 (MIT, ดู `vendor/THREE-LICENSE`)

ต้องต่ออินเทอร์เน็ตแค่สำหรับฟอนต์ ถ้าไม่มี หน้ายังทำงานด้วยฟอนต์ของระบบ

## API

| Method และ path | ใช้ทำอะไร |
|---|---|
| `GET /` | หน้าแดชบอร์ด |
| `GET /map` | แผนที่ประเทศไทย 3 มิติ |
| `GET /v1/sources` | สถิติของแต่ละแหล่งข้อมูล และรายชื่อแหล่งที่ตรวจแล้วแต่ใช้ไม่ได้ |
| `GET /v1/dashboard/stations` | ทุกสถานีวัดน้ำพร้อม `flood_level` เรียงจากวิกฤตลงมา |
| `GET /v1/tools` | tool ในรูปแบบ OpenAI และ system prompt สำหรับ AI core |
| `POST /v1/tools/call` | รัน tool ที่โมเดลเรียก คืนผลเป็น JSON พร้อมภาพแบบ base64 |
| `GET /v1/cameras?q=&kind=&lat=&lng=&radius_km=&limit=` | ค้นกล้องด้วยคำ (ไทยหรืออังกฤษ) และ/หรือระยะทาง ถ้าส่งพิกัดจะเรียงจากใกล้ไปไกล |
| `GET /v1/cameras/{key}` | ข้อมูลกล้องหนึ่งตัว `key` เป็น `bmatraffic:603`, `itic:ITICM_BMAMI0102` หรือแค่ id |
| `GET /v1/cameras/{key}/frame` | ข้อมูลภาพล่าสุด (path, url, เวลา) ส่ง `?format=jpeg` เพื่อรับไฟล์ภาพเลย |
| `GET /v1/cameras/{key}/context?radius_km=3` | กล้อง + ภาพล่าสุด + สถานีวัดน้ำใกล้ที่สุด 3 จุด |
| `GET /v1/water-stations?lat=&lng=&radius_km=&limit=` | สถานีวัดน้ำรอบจุดที่ส่งมา (ไม่ส่งพิกัด = ทุกสถานี) |
| `GET /v1/water-stations/{code}` | สถานีวัดน้ำหนึ่งจุด เช่น `WL.SSB.03` |
| `GET /v1/water-stations/{code}/context?radius_km=1&cameras=3` | สถานี + ระดับน้ำท่วม (`normal`, `warning`, `critical`, `unknown`) + ภาพจากกล้องใกล้ ๆ |
| `GET /v1/flood-watch?radius_km=1&cameras=3` | ทุกสถานีที่ระดับเตือนภัยหรือวิกฤต เรียงจากหนักไปเบา พร้อมภาพจากกล้องใกล้ ๆ |
| `GET /v1/frames/{source}/{id}/{file}` | ไฟล์ภาพตาม `url` ที่ได้จาก frame |
| `GET /healthz` | ตรวจว่า service ทำงาน |

`flood_level` คำนวณจากระดับน้ำเทียบกับเกณฑ์ของสถานีนั้นเอง `margin_to_critical_m` คือระยะที่เหลือก่อนถึงระดับวิกฤต ค่าติดลบแปลว่าน้ำเกินระดับวิกฤตแล้ว สถานีที่ กทม. แจ้งว่า "ขัดข้อง" ได้ค่า `unknown`

รหัสข้อผิดพลาด:
- `400` ค่าที่ส่งมาผิด
- `401` API key ผิด
- `404` ไม่มีกล้องหรือสถานีนี้
- `502` เว็บต้นทางล่มหรือส่งข้อมูลที่ใช้ไม่ได้
- `504` หมดเวลา

ถ้ากล้องตัวหนึ่งดึงภาพไม่ได้ คำตอบ `context` ยังได้ครบ โดยมี `frame_error` ของกล้องตัวนั้น ถ้ากล้องล่มแต่เคยมีภาพภายในเวลาเก็บ จะได้ภาพเก่าพร้อม `"stale": true` ถ้าเว็บต้นทางล่มตอนเริ่ม จะใช้รายชื่อชุดล่าสุดใน `data/catalog/`

## ตั้งค่า (environment variables)

| ตัวแปร | ค่าเริ่มต้น | ความหมาย |
|---|---|---|
| `CCTV_ADDR` | `127.0.0.1:8090` | ที่อยู่ที่ API รอรับ |
| `CCTV_API_KEY` | ไม่มี | ถ้าตั้งไว้ ทุก request ยกเว้น `/healthz` ต้องส่ง `Authorization: Bearer <key>` ต้องตั้งเมื่อเปิดรับนอก localhost |
| `CCTV_DATA_DIR` | `data` | ที่เก็บภาพ รายชื่อ และ audit log |
| `CCTV_FRAME_CACHE` | `60s` | ใช้ภาพเดิมซ้ำนานเท่าไรก่อนดึงใหม่ |
| `CCTV_CATALOG_CACHE` | `6h` | รอบอัปเดตรายชื่อกล้อง |
| `CCTV_STATION_CACHE` | `5m` | รอบอัปเดตระดับน้ำ |
| `CCTV_FRAME_RETENTION` | `24h` | ลบภาพที่เก่ากว่านี้ (เก็บภาพล่าสุดของแต่ละกล้องไว้เสมอ) |
| `CCTV_PRIVACY_BLOCK` | `0` | `0` = เก็บภาพต้นฉบับ, 2 ขึ้นไป = ขนาด block ของ mosaic |
| `CCTV_MAX_CONCURRENT` | `4` | จำนวนคำขอพร้อมกันสูงสุดไปยังเว็บต้นทาง |
| `CCTV_HTTP_TIMEOUT` | `15s` | timeout ต่อคำขอไป bmatraffic และ bmawater |
| `CCTV_ITIC_TIMEOUT` | `45s` | timeout ต่อภาพจาก stream ของ iTIC |
| `CCTV_FFMPEG` | หาใน PATH | path ของ `ffmpeg` |
