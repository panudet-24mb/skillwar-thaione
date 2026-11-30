"use client";

import Link from "next/link";
import { useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Badge, Icon, type ServiceState } from "@/components/Icons";
import { SERVICES, categoryOf, chatHref } from "./data";

function DoneMessage({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLParagraphElement>(null);
  useEffect(() => ref.current?.focus(), []);
  return (
    <p className="done-msg" role="status" tabIndex={-1} ref={ref}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5" /></svg>
      <span>{children}</span>
    </p>
  );
}

export function Identity() {
  const [sent, setSent] = useState(false);
  return (
    <section className="identity" id="identity" aria-labelledby="id-title">
      <div className="wrap id-grid">
        <div className="reveal">
          <h2 id="id-title" className="h2">ยืนยันตัวตนครั้งเดียว<br /><span className="nw">ใช้ได้ทั้งรัฐและเอกชน</span></h2>
          <p className="sub" style={{ fontSize: "var(--text-md)" }}>แนวทางต่อไป: เชื่อมตัวตนกับ ThaID สำหรับคนไทย และ NDID สำหรับบริการของเอกชน ข้อมูลแต่ละชิ้นถูกส่งเฉพาะเมื่อคุณกดยินยอม</p>
          <ol className="flow">
            <li><span className="fnum">1</span><div><b>ยืนยันตัวตน</b><small>ระบบสาธิตใช้เบอร์โทร (ยังไม่มี OTP) ระบบจริงจะใช้ ThaID หรือ NDID</small></div></li>
            <li><span className="fnum">2</span><div><b>เลือกว่าจะส่งข้อมูลอะไร ให้ใคร</b><small>เช่น ส่งชื่อและที่อยู่ให้บริษัทประกัน แต่ไม่ส่งข้อมูลสุขภาพ</small></div></li>
            <li><span className="fnum">3</span><div><b>ThaiOne กรอกฟอร์มให้ คุณตรวจแล้วกดส่ง</b><small>คำขอถึงเจ้าหน้าที่ แล้วติดตามสถานะได้ที่หน้าคำขอของฉัน</small></div></li>
          </ol>
          <p className="fine-note">ThaID สำหรับเอกชนยังไม่เปิดเป็นการทั่วไป ส่วนนี้แสดงแนวทางเมื่อเปิดใช้</p>
        </div>
        <div className="consent reveal" style={{ ["--k" as string]: 1 }} aria-label="ตัวอย่างหน้าขอความยินยอม">
          <div className="who"><b><span className="av" aria-hidden="true" />ต่อประกันรถยนต์</b><span className="pill-tag">ตัวอย่าง</span></div>
          <p className="consent-q">บริษัทประกันขอข้อมูลต่อไปนี้เพื่อต่อกรมธรรม์</p>
          <ul className="consent-list">
            <li><label><input type="checkbox" defaultChecked data-testid="consent-id-checkbox" /> ชื่อ-นามสกุล และเลขบัตรประชาชน</label><small>จาก ThaID</small></li>
            <li><label><input type="checkbox" defaultChecked data-testid="consent-car-checkbox" /> ทะเบียนรถและวันหมดอายุภาษี</label><small>จากกรมการขนส่งทางบก</small></li>
            <li><label><input type="checkbox" data-testid="consent-contact-checkbox" /> เบอร์โทรและอีเมล</label><small>จากโปรไฟล์ ThaiOne</small></li>
          </ul>
          {sent ? (
            <DoneMessage>ส่งข้อมูลให้บริษัทประกันแล้ว (ตัวอย่าง)</DoneMessage>
          ) : (
            <div className="acts">
              <button type="button" className="btn sm" onClick={() => setSent(true)} data-testid="consent-accept-button">ยินยอมและส่ง</button>
              <button type="button" className="btn ghost sm" data-testid="consent-decline-button">ไม่ยินยอม</button>
            </div>
          )}
          <p className="consent-foot">ตัวอย่างแนวคิด · ข้อมูลส่งตรงถึงบริษัทที่คุณเลือก</p>
        </div>
      </div>
    </section>
  );
}

const STATE_ROW = (label: string, s: ServiceState) => (
  <div className="mini-row"><span>{label}</span><Badge state={s} /></div>
);

const PANELS: { title: string; desc: string; msgs: ReactNode[] }[] = [
  {
    title: "ถามประโยคเดียว ได้ขั้นตอนครบ",
    desc: "เรื่องที่เกี่ยวกับหลายหน่วยงาน ผู้ช่วยเรียงลำดับให้เป็นรายการเดียว",
    msgs: [
      <p className="you" key="a">ใบขับขี่หมดเดือนหน้า แล้วก็เพิ่งย้ายบ้าน ต้องทำอะไรก่อน</p>,
      <div className="bot" key="b"><b>เรื่องนี้เกี่ยวกับ 2 หน่วยงาน เรียงให้แล้ว</b>
        {STATE_ROW("1. ย้ายที่อยู่ผ่านแอป ThaID", "ok")}
        {STATE_ROW("2. อบรมต่อใบขับขี่ออนไลน์", "ok")}
        {STATE_ROW("3. จองคิวขนส่งใกล้บ้านใหม่ แล้วไปทดสอบ", "part")}
        <small>สอบถาม: กรมการปกครอง 1548 · กรมการขนส่งทางบก 1584</small></div>,
    ],
  },
  {
    title: "ดูสภาพจราจรจากกล้องสาธารณะ",
    desc: "ผู้ช่วยใช้ข้อมูล CCTV ล่าสุด บอกกล้องและเวลาของข้อมูลทุกครั้ง",
    msgs: [
      <p className="you" key="a">หน้าสำนักงานเขตตอนนี้รถติดไหม</p>,
      <div className="photo" aria-hidden="true" key="p"><Icon id="i-car" /><small>กล้อง CAM-01 · 10:42 น.</small></div>,
      <div className="bot" key="b"><b>รถค่อนข้างหนาแน่น</b><dl className="kv"><dt>รถ</dt><dd>38 คัน</dd><dt>คน</dt><dd>12 คน</dd><dt>ระดับ</dt><dd>ปานกลาง</dd></dl></div>,
    ],
  },
  {
    title: "กรอกแบบฟอร์มผ่านแชท",
    desc: "ผู้ช่วยถามข้อมูลทีละช่อง แล้วสร้างร่างหนังสือมอบอำนาจหรือคำร้องทั่วไปให้ตรวจ",
    msgs: [
      <p className="you" key="a">อยากทำหนังสือมอบอำนาจให้น้องไปต่อบัตรแทน</p>,
      <div className="bot" key="b"><b>ได้เลยค่ะ ขอชื่อผู้รับมอบอำนาจก่อนนะคะ</b><small>ผู้ช่วยจะถามทีละช่อง แล้วสร้างร่างให้คุณตรวจ</small></div>,
    ],
  },
  {
    title: "เรื่องสำคัญ รอคุณยืนยัน",
    desc: "ผู้ช่วยไม่ยื่นเรื่อง ไม่จ่ายเงิน และไม่ขอรหัสผ่านแทนคุณ ทุกอย่างคุณกดเอง",
    msgs: [
      <div className="confirm" key="c"><b>ตรวจร่างก่อนยื่น</b><p>หนังสือมอบอำนาจ · ข้อมูลครบแล้ว กดยืนยันเพื่อยื่นเรื่องถึงเจ้าหน้าที่</p></div>,
      <div className="bot" key="b"><small>ผู้ช่วยไม่ขอรหัสผ่านของระบบรัฐใด ๆ</small></div>,
    ],
  },
];

export function Assistant() {
  const [sel, setSel] = useState(0);
  const tabs = useRef<(HTMLButtonElement | null)[]>([]);
  const select = (i: number, focus: boolean) => {
    setSel(i);
    if (focus) tabs.current[i]?.focus();
  };
  const onKey = (e: KeyboardEvent, i: number) => {
    const n = PANELS.length;
    const step = ({ ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 } as Record<string, number>)[e.key];
    if (step) { e.preventDefault(); select((i + step + n) % n, true); }
    if (e.key === "Home") { e.preventDefault(); select(0, true); }
    if (e.key === "End") { e.preventDefault(); select(n - 1, true); }
  };
  return (
    <section className="assistant" id="assistant" aria-labelledby="as-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="as-title" className="h2">ผู้ช่วยที่บอกครบ<br /><span className="nw">แต่คุณ<wbr />เป็นคน<wbr />ตัดสินใจ</span></h2>
          <p className="sub">ตอบจากคู่มือสำหรับประชาชน 4,429 กระบวนงาน ทุกเรื่องที่ต้องส่ง ผู้ช่วยจะขึ้นการ์ดให้คุณกดยืนยันก่อนเสมอ</p>
        </div>
        <div className="as-grid reveal">
          <div className="tabs" role="tablist" aria-label="สิ่งที่ผู้ช่วยทำได้" aria-orientation="vertical">
            {PANELS.map((p, i) => (
              <button
                key={p.title}
                ref={(el) => { tabs.current[i] = el; }}
                className="tab"
                role="tab"
                id={`tb${i + 1}`}
                aria-controls="stage"
                aria-selected={sel === i}
                tabIndex={sel === i ? 0 : -1}
                onClick={() => select(i, false)}
                onKeyDown={(e) => onKey(e, i)}
                data-testid={`assistant-tab-${i + 1}`}
              >
                <span className="bg" aria-hidden="true" />
                <span className="n">0{i + 1}</span>
                <span><b>{p.title}</b><span>{p.desc}</span></span>
              </button>
            ))}
          </div>
          <div className="stage">
            <div className="chat" id="stage" role="tabpanel" aria-labelledby={`tb${sel + 1}`} tabIndex={0}>
              <div className="chat-head"><b><span className="av" aria-hidden="true" />ผู้ช่วย ThaiOne</b><span className="pill-tag">ตัวอย่าง</span></div>
              <div className="msgs" key={sel}>
                {PANELS[sel].msgs.map((m, i) => <div className="msg on" key={i}>{m}</div>)}
              </div>
              <div className="acts"><Link className="btn sm" href="/chat" data-testid="assistant-try-link">ลองถามน้องช้าง</Link></div>
            </div>
            <p className="cap">ภาพตัวอย่างการใช้งาน ข้อมูลในบทสนทนาเป็นข้อมูลสมมติ</p>
          </div>
        </div>
      </div>
    </section>
  );
}

type Filter = "all" | ServiceState;

export function Services() {
  const [filter, setFilter] = useState<Filter>("all");
  const shown = SERVICES.filter((s) => filter === "all" || s[2] === filter);
  const opts: { v: Filter; label: string; icon?: string }[] = [
    { v: "all", label: "ทั้งหมด" },
    { v: "ok", label: "ออนไลน์ได้ครบ", icon: "i-ok" },
    { v: "part", label: "ออนไลน์บางขั้น", icon: "i-part" },
    { v: "visit", label: "ต้องไปสำนักงาน", icon: "i-visit" },
  ];
  return (
    <section className="cat" id="services" aria-labelledby="svc-title">
      <div className="wrap">
        <div className="center reveal">
          <h2 id="svc-title" className="h2">เรื่องที่คนถามบ่อย<br /><span className="nw">ทั้งรัฐและเอกชน</span></h2>
          <p className="sub">ทุกบริการมีป้ายบอกว่าทำจบที่บ้านได้ไหม จะได้ไม่ต้องเสียเที่ยว กดการ์ดเพื่อถามต่อได้เลย</p>
        </div>
        <fieldset className="filter">
          <legend>แสดงเฉพาะ</legend>
          {opts.map((o) => (
            <label key={o.v}>
              <input type="radio" name="f" value={o.v} checked={filter === o.v} onChange={() => setFilter(o.v)} data-testid={`services-filter-${o.v}`} />
              <span>{o.icon && <Icon id={o.icon} />}{o.label}</span>
            </label>
          ))}
        </fieldset>
        <p className="count" aria-live="polite">
          {filter === "all"
            ? `${SERVICES.length} เรื่องที่ถามบ่อย จากคู่มือสำหรับประชาชน 4,429 กระบวนงาน`
            : `แสดง ${shown.length} จาก ${SERVICES.length} เรื่อง`}
        </p>
        <ul className="tiles">
          {shown.map(([n, a, s, q]) => {
            const [cc, ci] = categoryOf(n, a);
            return (
              <li key={n}>
                <Link className={`tile ${cc}`} href={chatHref(q)} data-testid="services-tile">
                  <span className="tile-head"><span className="ico"><Icon id={ci} /></span><span className="agency">{a.split(" · ")[0]}</span></span>
                  <b>{n}</b>
                  <small>{a.split(" · ")[1] || ""}</small>
                  <span className="tile-foot"><Badge state={s} /><span className="ask-txt">ถามเรื่องนี้<Icon id="i-arrow" /></span></span>
                </Link>
              </li>
            );
          })}
          <li><Link className="tile ask-more" href="/chat" data-testid="services-ask-more"><Icon id="i-plus" /> ไม่อยู่ในนี้? ถามได้เลย</Link></li>
        </ul>
        <div className="legend">
          <span><Badge state="ok" /> ยื่นจนจบได้จากมือถือ</span>
          <span><Badge state="part" /> อบรมหรือจองคิวออนไลน์ แล้วไปตามนัด</span>
          <span><Badge state="visit" /> บอกเอกสารให้เตรียมก่อนไป</span>
        </div>
      </div>
    </section>
  );
}
