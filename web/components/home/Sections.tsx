/* Static sections of the home page, ported from mockup/index.html markup (FR7.1). */
import Link from "next/link";
import { ElephantSvg, Icon } from "@/components/Icons";
import { Marker } from "./Hero";
import { chatHref } from "./data";

function Photo({ name, alt, sizes }: { name: string; alt: string; sizes: string }) {
  return (
    <picture className="ph">
      <source type="image/webp" srcSet={`/assets/${name}-640.webp 640w, /assets/${name}-1200.webp 1200w`} sizes={sizes} />
      <img src={`/assets/${name}.jpg`} width={1536} height={1024} alt={alt} loading="lazy" decoding="async" />
    </picture>
  );
}

const k = (n: number) => ({ ["--k" as string]: n });

export function Story() {
  return (
    <section className="story" id="story" aria-labelledby="story-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="story-title" className="h2">ติดต่อหนึ่งเรื่อง<br /><span className="nw">ไม่ควร<wbr />ต้องเปิด<wbr />ห้าเว็บ</span></h2>
        </div>
        <div className="story-grid">
          <article className="beat t-lilac reveal" style={k(0)}>
            <span className="num">01 / 03</span>
            <h3>วันนี้ของคุณ</h3>
            <p>ค้นว่าเรื่องนี้เป็นของหน่วยงานไหน เปิดเว็บกรม แอปธนาคาร แอปประกัน แล้วโทรถามอีกสองสาย ทุกที่ขอเอกสารชุดเดิมซ้ำ</p>
          </article>
          <article className="beat t-peach reveal" style={k(1)}>
            <span className="num">02 / 03</span>
            <h3>ถ้าพลาดไปหนึ่งขั้น</h3>
            <p>ไปถึงสำนักงานแล้วเอกสารไม่ครบ หรือรู้ทีหลังว่าเรื่องนี้ทำออนไลน์ได้ตั้งแต่แรก ต้องลางานอีกวัน</p>
          </article>
          <article className="beat us reveal" style={k(2)}>
            <span className="num">03 / 03</span>
            <h3>กับ ThaiOne</h3>
            <p>ถามครั้งเดียว ThaiOne ช่วยกรอกแบบฟอร์มจากข้อมูลที่คุณให้ แล้วให้คุณตรวจและกดยืนยันเอง</p>
            <div className="ring-line" aria-hidden="true" />
          </article>
        </div>
      </div>
    </section>
  );
}

export function WhoSection() {
  const cards = [
    { img: "people-phone", alt: "หญิงไทยถือโทรศัพท์ในคาเฟ่ ยิ้มหลังทำธุระเสร็จ", tag: "ประชาชน", h: "ทำเอกสารจากมือถือ", p: "ต่อใบขับขี่ แจ้งเกิด แจ้งตาย ย้ายทะเบียนบ้าน กรอกครั้งเดียว ใช้ซ้ำได้ทุกหน่วยงาน" },
    { img: "foreigner", alt: "ชาวต่างชาติในกรุงเทพฯ ใช้โทรศัพท์บนทางเท้า มีรถตุ๊กตุ๊กด้านหลัง", tag: "Foreigners", h: "Life admin in English", p: "แจ้งที่พัก 90 วัน ต่อวีซ่า ใบอนุญาตทำงาน ถามเป็นภาษาอังกฤษ ได้คำตอบพร้อมขั้นตอนจริง", en: true },
    { img: "business", alt: "ที่ปรึกษาประกันกับลูกค้าคุยกันหน้าแท็บเล็ต", tag: "ธุรกิจ", h: "ต่อประกัน เปิดบัญชี ในขั้นเดียว", p: "ลูกค้ายืนยันตัวตนและส่งข้อมูลที่ยินยอมให้บริษัทได้ทันที ไม่ต้องขอสำเนาบัตร" },
    { img: "government", alt: "เจ้าหน้าที่รัฐตรวจคำขอที่เคาน์เตอร์บริการ", tag: "หน่วยงานรัฐ", h: "รับเรื่องครบ ติดตามสถานะได้", p: "รับคำขอที่ข้อมูลครบ เปิดดูแบบฟอร์มที่กรอกแล้ว และเปลี่ยนสถานะได้จากหน้าหลังบ้าน" },
  ];
  return (
    <section className="who-sec" id="who" aria-labelledby="who-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="who-title" className="h2">ตัวกลางเดียว<br /><span className="nw">สำหรับทุกคนในไทย</span></h2>
          <p className="sub">ประชาชน ชาวต่างชาติ ธุรกิจ และหน่วยงานรัฐ ใช้ระบบเดียวกัน แต่ละฝั่งเห็นสิ่งที่ตัวเองต้องใช้</p>
        </div>
        <div className="who-grid">
          {cards.map((c, i) => (
            <article className="who-card reveal" style={k(i)} key={c.img}>
              <Photo name={c.img} alt={c.alt} sizes="(max-width: 62rem) 100vw, 25vw" />
              <div className="who-body">
                <span className="pill-tag" lang={c.en ? "en" : undefined}>{c.tag}</span>
                <h3 lang={c.en ? "en" : undefined}>{c.h}</h3>
                <p>{c.p}</p>
              </div>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

export function Kiosk() {
  return (
    <section className="kiosk" id="kiosk" aria-labelledby="kiosk-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="kiosk-title" className="h2">ไม่ถนัดมือถือ<br /><span className="nw">ไปที่ตู้ ThaiOne</span></h2>
          <p className="sub">ตู้บริการที่คุยด้วยเสียงได้ ตั้งในสำนักงานเขต ศาลาชุมชน และร้านยา แจ้งเกิด แจ้งตาย หรือถามเรื่องสิทธิ ทำจบที่ตู้เดียว</p>
        </div>
        <div className="kiosk-grid">
          <figure className="k-main reveal">
            <Photo name="hero-kiosk" alt="หญิงไทยสูงวัยพูดคุยกับตู้ ThaiOne ในสำนักงานเขต มีญาติยืนข้าง ๆ" sizes="(max-width: 62rem) 100vw, 60vw" />
            <figcaption><b>ตู้ผู้ช่วย AI แบบพูดคุย</b>พูดภาษาไทยได้ทั้งสำเนียงกลางและถิ่น แล้วพิมพ์ใบรับเรื่องได้ทันที</figcaption>
          </figure>
          <figure className="k-side reveal" style={k(1)}>
            <Photo name="kiosk-health" alt="ชายไทยวัดความดันที่ตู้ตรวจสุขภาพ ThaiOne มีพยาบาลดูแล" sizes="(max-width: 62rem) 100vw, 40vw" />
            <figcaption><b>ตู้ตรวจสุขภาพ</b>วัดความดัน ชีพจร น้ำหนัก แล้วส่งผลเข้าระบบโรงพยาบาลของรัฐเมื่อคุณยินยอม</figcaption>
          </figure>
          <figure className="k-side reveal" style={k(2)}>
            <Photo name="rural-kiosk" alt="คู่สามีภรรยาชาวนาใช้ตู้ ThaiOne ในศาลาชุมชน มีอาสาสมัครช่วย" sizes="(max-width: 62rem) 100vw, 40vw" />
            <figcaption><b>ตู้ในชุมชน</b>มีอาสาสมัครช่วยใช้งาน ลูกหลานยืนยันแทนผู้สูงอายุได้เมื่อได้รับมอบสิทธิ์</figcaption>
          </figure>
        </div>
      </div>
    </section>
  );
}

export function Community() {
  return (
    <section className="community" id="community" aria-labelledby="com-title">
      <div className="wrap com-grid">
        <figure className="com-photo reveal">
          <Photo name="city-iot" alt="ถนนชุมชนในกรุงเทพฯ ยามเย็น มีเซนเซอร์สิ่งแวดล้อมและกล้องสาธารณะบนเสาไฟ" sizes="(max-width: 62rem) 100vw, 50vw" />
        </figure>
        <div className="reveal" style={k(1)}>
          <h2 id="com-title" className="h2">กล้องสาธารณะ<br /><span className="nw">ช่วยบอกสภาพเมือง</span></h2>
          <p className="sub" style={{ fontSize: "var(--text-md)" }}>AI ของทีม CCTV ส่งตัวเลขภาพรวม เช่น จำนวนรถ ความหนาแน่น และเหตุที่ตรวจพบ ผู้ช่วยใช้ข้อมูลล่าสุดตอบเรื่องการจราจรและบอกกล้องกับเวลาที่ใช้เสมอ</p>
          <ul className="com-list">
            <li><span className="dot t-sky"><Icon id="i-pin" /></span><div><b>ข้อมูลล่าสุดต่อกล้อง</b><small>ระบุจุดติดตั้งและเวลาที่สังเกต</small></div></li>
            <li><span className="dot t-mint"><Icon id="i-lock" /></span><div><b>ไม่ระบุตัวบุคคล</b><small>ไม่จดจำใบหน้า ไม่ติดตามบุคคล ใช้ดูภาพรวมเท่านั้น</small></div></li>
            <li><span className="dot t-lemon"><Icon id="i-car" /></span><div><b>ถามน้องช้างได้เลย</b><small>เช่น ตอนนี้แถวหน้าสำนักงานเขตรถติดไหม</small></div></li>
          </ul>
          <div className="acts"><Link className="btn" href={chatHref("ตอนนี้รถติดไหม")} data-testid="community-traffic-link">ถามเรื่องจราจร</Link></div>
        </div>
      </div>
    </section>
  );
}

export function Partners() {
  const items = [
    { t: "t-lilac", h: "แบบฟอร์มภาครัฐ", p: "หนังสือมอบอำนาจและคำร้องทั่วไป กรอกผ่านแชท พิมพ์เป็นเอกสารที่จัดหน้าตามแบบต้นฉบับ", tag: "หน่วยงานรัฐ" },
    { t: "t-sky", h: "ข้อมูลเมืองจากกล้องสาธารณะ", p: "AI สรุปภาพจากกล้องสาธารณะเป็นตัวเลขภาพรวม เช่น ความหนาแน่นจราจร จุดเกิดเหตุ ไม่ระบุตัวบุคคล", tag: "หน่วยงานรัฐ" },
    { t: "t-mint", h: "API กลางสำหรับทุกช่องทาง", p: "เว็บ แอป และตู้ Kiosk เรียก API ชุดเดียวกันตาม OpenAPI contract", tag: "ทีมพัฒนา" },
    { t: "t-peach", h: "ตู้ ThaiOne ในพื้นที่ของคุณ", p: "ร้านยา ห้าง สาขาธนาคาร เป็นจุดตั้งตู้ได้ ได้ทั้งลูกค้าเข้าร้านและส่วนแบ่งค่าบริการ", tag: "เอกชน" },
  ];
  return (
    <section className="partners" id="partners" aria-labelledby="pt-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="pt-title" className="h2">สำหรับหน่วยงานรัฐ<br /><span className="nw">และพาร์ตเนอร์เอกชน</span></h2>
          <p className="sub">เชื่อมครั้งเดียว เข้าถึงผู้ใช้ทั้งประเทศ ทั้งบนมือถือ เว็บ และตู้บริการ</p>
        </div>
        <div className="pt-grid">
          {items.map((x, i) => (
            <article className={`pt ${x.t} reveal`} style={k(i)} key={x.h}>
              <h3>{x.h}</h3><p>{x.p}</p><span className="pt-tag">{x.tag}</span>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

export function PromiseSection() {
  return (
    <section className="promise" aria-labelledby="pr-title">
      <div className="wrap">
        <div className="promise-box reveal">
          <div>
            <h2 id="pr-title" className="h2">ช่วยคุณได้<br /><span className="nw">โดยคุณยังคุมเอง</span></h2>
            <p className="sub" style={{ fontSize: "var(--text-md)" }}>ผลการพิจารณาเป็นของหน่วยงานเจ้าของเรื่องเสมอ ThaiOne ส่งเรื่องเมื่อคุณกดยืนยันเท่านั้น</p>
          </div>
          <ul>
            <li><b><span className="dot t-sky"><Icon id="i-lock" /></span>ไม่ขอรหัสผ่าน</b><span>ผู้ช่วยไม่ขอรหัสผ่านของระบบรัฐใด ๆ</span></li>
            <li><b><span className="dot t-lemon"><Icon id="i-book" /></span>บอกแหล่งทุกคำตอบ</b><span>ทุกคำตอบอ้างอิงคู่มือสำหรับประชาชน พร้อมหน่วยงาน ระยะเวลา และค่าธรรมเนียม</span></li>
            <li><b><span className="dot t-peach"><Icon id="i-hand" /></span>คุณกดยืนยันเอง</b><span>ทุกฟอร์มที่ผู้ช่วยร่างให้ แสดงให้ตรวจก่อน และส่งเมื่อคุณกดยืนยัน</span></li>
            <li><b><span className="dot t-lilac"><Icon id="i-phone" /></span>ไม่แน่ใจ ไม่เดา</b><span>ถ้าไม่พบข้อมูล ผู้ช่วยบอกตรง ๆ และแนะนำ 1111 หรือ info.go.th</span></li>
          </ul>
        </div>
      </div>
    </section>
  );
}

export function Faq() {
  const items = [
    ["ThaiOne เป็นเว็บไซต์ของรัฐไหม", "ยังไม่ใช่ นี่เป็นระบบสาธิต เป้าหมายคือทำงานร่วมกับหน่วยงานรัฐ และพาไปยังช่องทางทางการ"],
    ["ต้องเสียเงินไหม", "ไม่ต้อง ถามและยื่นเรื่องผ่าน ThaiOne ได้ฟรี ค่าธรรมเนียมราชการ (ถ้ามี) จ่ายกับหน่วยงานโดยตรง"],
    ["ต้องเข้าสู่ระบบไหม", "ถามทั่วไปไม่ต้อง ถ้าจะยื่นเรื่องหรือติดตามคำขอ ต้องเข้าสู่ระบบด้วยเบอร์โทร ระบบสาธิตนี้ยังไม่มี OTP"],
    ["ถ้าคำตอบผิดทำยังไง", "ทุกคำตอบมีแหล่งข้อมูลให้ตรวจซ้ำ ถ้าไม่แน่ใจโทร 1111 หรือดูที่ info.go.th"],
    ["ผู้สูงอายุที่พิมพ์ไม่คล่องใช้ได้ไหม", "ได้ ปรับตัวอักษรให้ใหญ่ได้ที่ปุ่ม ก ด้านบน หรือเลือกโหมดคุยกับ avatar แล้วพูดแทนพิมพ์"],
  ];
  return (
    <section className="faq" id="faq" aria-labelledby="faq-title">
      <div className="wrap">
        <div className="center reveal"><h2 id="faq-title" className="h2">คำถามที่พบบ่อย</h2></div>
        <div className="faq-list">
          {items.map(([q, a]) => (
            <details key={q}>
              <summary>{q}<span className="pm" aria-hidden="true"><Icon id="i-plus" /></span></summary>
              <p>{a}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}

export function Final() {
  return (
    <footer className="final" aria-labelledby="final-title">
      <div className="wrap">
        <h2 id="final-title" className="reveal">
          <span className="nw">ทุกเรื่องในไทย</span><br />
          <span className="nw"><span className="mark">จบที่<Marker /></span> ThaiOne</span>
        </h2>
        <p className="lead">ไม่ต้องจำว่าเรื่องไหนอยู่เว็บไหน ใช้ได้ทั้งบนมือถือ เว็บ และตู้ ThaiOne ใกล้บ้าน</p>
        <div className="acts">
          <span className="ring cta-ring"><Link className="btn" href="/chat" data-testid="final-ask-link">ถาม ThaiOne</Link></span>
          <Link className="btn ghost" href="/#services" data-testid="final-services-link">ดูบริการทั้งหมด</Link>
        </div>
        <div className="hot">
          <a href="tel:1111"><small>ร้องเรียน / ไม่แน่ใจว่าติดต่อใคร</small><b>1111</b></a>
          <a href="tel:1567"><small>ศูนย์ดำรงธรรม</small><b>1567</b></a>
          <a href="tel:1300"><small>ศูนย์ช่วยเหลือสังคม</small><b>1300</b></a>
          <a href="tel:191" className="sos"><small>เหตุด่วนเหตุร้าย</small><b>191</b></a>
        </div>
        <div className="foot">
          <span>ระบบสาธิต ไม่ได้เป็นตัวแทนของหน่วยงานรัฐใด · ฐานข้อมูลตั้งต้น: <a href="https://data.go.th" target="_blank" rel="noopener">คู่มือสำหรับประชาชน 4,429 กระบวนงาน (ก.พ.ร. · data.go.th)</a></span>
          <span><a href="https://www.info.go.th" target="_blank" rel="noopener">info.go.th</a></span>
        </div>
        <p className="wordmark" aria-hidden="true">ThaiOne</p>
      </div>
    </footer>
  );
}

/** Floating mascot button: opens the chat mode. */
export function BuddyLink() {
  return (
    <div className="buddy">
      <Link className="buddy-btn" href="/chat" aria-label="คุยกับน้องวัน ผู้ช่วย ThaiOne" data-testid="home-buddy-link">
        <span className="buddy-shadow" aria-hidden="true" />
        <span className="buddy-fallback"><ElephantSvg /></span>
      </Link>
    </div>
  );
}
