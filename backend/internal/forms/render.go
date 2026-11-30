package forms

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"thaione/backend/internal/model"
)

var thaiMonths = []string{"มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน",
	"กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม"}

// ThaiDate formats YYYY-MM-DD as a Thai Buddhist-era date; other input is returned unchanged.
func ThaiDate(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%d %s พ.ศ. %d", t.Day(), thaiMonths[t.Month()-1], t.Year()+543)
}

type documentView struct {
	Title     string
	Code      string
	D         model.FormData
	Fields    []model.FormField
	Submitted string
	ID        int64
}

var documentTemplate = template.Must(template.New("doc").Funcs(template.FuncMap{
	"thaidate": ThaiDate,
	"or": func(v, fallback string) string {
		if v == "" {
			return fallback
		}
		return v
	},
}).Parse(documentHTML))

// RenderDocument renders a printable HTML page laid out like the paper form (FR5.4).
// html/template escapes every user value.
func RenderDocument(t model.FormTemplate, s model.Submission) ([]byte, error) {
	data := model.FormData{}
	for _, f := range t.Fields {
		data[f.Key] = "" // every key must exist for the template's typed helpers
	}
	for k, v := range s.Data {
		data[k] = v
	}
	view := documentView{
		Title: t.Title, Code: t.Code, D: data, Fields: t.Fields, ID: s.ID,
		Submitted: s.CreatedAt.In(bangkokLocation()).Format("2006-01-02 15:04"),
	}
	var buf bytes.Buffer
	if err := documentTemplate.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("render document %d: %w", s.ID, err)
	}
	return buf.Bytes(), nil
}

func bangkokLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return time.FixedZone("ICT", 7*3600)
	}
	return loc
}

const blank = "........................................"

const documentHTML = `<!doctype html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
  @page { size: A4; margin: 2cm 2cm 2cm 2.5cm; }
  body { font-family: "TH Sarabun New", "Sarabun", "Noto Sans Thai", sans-serif; font-size: 16pt; line-height: 1.6; color: #000; max-width: 17cm; margin: 1.5cm auto; }
  h1 { text-align: center; font-size: 20pt; margin: 0 0 0.6em; }
  .right { margin-left: 50%; }
  .fill { border-bottom: 1px dotted #000; padding: 0 0.3em; white-space: pre-wrap; }
  p { margin: 0.3em 0; text-indent: 2.5em; }
  p.plain { text-indent: 0; }
  .stamp { float: right; border: 1px solid #000; width: 3cm; height: 2.4cm; font-size: 11pt; text-align: center; padding-top: 0.6cm; box-sizing: border-box; }
  .signs { margin-top: 1.6em; display: grid; grid-template-columns: 1fr 1fr; gap: 1.2em 2em; }
  .sign { text-align: center; }
  .note { margin-top: 2em; font-size: 11pt; color: #444; border-top: 1px solid #ccc; padding-top: 0.4em; }
  .print { position: fixed; top: 1em; right: 1em; font: 14px sans-serif; padding: 0.5em 1em; }
  @media print { .print, .note { display: none; } body { margin: 0 auto; } }
</style>
</head>
<body>
<button class="print" onclick="window.print()">พิมพ์ / บันทึกเป็น PDF</button>
{{if eq .Code "power_of_attorney"}}
<div class="stamp">ติดอากรแสตมป์</div>
<h1>หนังสือมอบอำนาจ</h1>
<div class="right">เขียนที่ <span class="fill">{{or .D.written_at "` + blank + `"}}</span></div>
<div class="right">วันที่ <span class="fill">{{or (thaidate .D.date) "` + blank + `"}}</span></div>
<p>ข้าพเจ้า <span class="fill">{{or .D.grantor_name "` + blank + `"}}</span>
เลขประจำตัวประชาชน <span class="fill">{{or .D.grantor_id_card "` + blank + `"}}</span>
อยู่ที่ <span class="fill">{{or .D.grantor_address "` + blank + `"}}</span></p>
<p>ขอมอบอำนาจให้ <span class="fill">{{or .D.grantee_name "` + blank + `"}}</span>
เลขประจำตัวประชาชน <span class="fill">{{or .D.grantee_id_card "` + blank + `"}}</span>
อยู่ที่ <span class="fill">{{or .D.grantee_address "` + blank + `"}}</span></p>
<p>เป็นผู้มีอำนาจกระทำการแทนข้าพเจ้าในเรื่อง <span class="fill">{{or .D.matter "` + blank + `"}}</span>
ณ <span class="fill">{{or .D.agency "` + blank + `"}}</span></p>
<p>การใดที่ผู้รับมอบอำนาจได้กระทำไปตามหนังสือมอบอำนาจนี้ ให้ถือเสมือนว่าข้าพเจ้าได้กระทำด้วยตนเองทุกประการ
เพื่อเป็นหลักฐาน ข้าพเจ้าจึงได้ลงลายมือชื่อไว้เป็นสำคัญต่อหน้าพยาน</p>
<div class="signs">
  <div class="sign">ลงชื่อ ..............................ผู้มอบอำนาจ<br>( {{or .D.grantor_name "` + blank + `"}} )</div>
  <div class="sign">ลงชื่อ ..............................ผู้รับมอบอำนาจ<br>( {{or .D.grantee_name "` + blank + `"}} )</div>
  <div class="sign">ลงชื่อ ..............................พยาน<br>( ` + blank + ` )</div>
  <div class="sign">ลงชื่อ ..............................พยาน<br>( ` + blank + ` )</div>
</div>
{{else if eq .Code "general_petition"}}
<h1>คำร้องทั่วไป</h1>
<div class="right">เขียนที่ <span class="fill">{{or .D.written_at "` + blank + `"}}</span></div>
<div class="right">วันที่ <span class="fill">{{or (thaidate .D.date) "` + blank + `"}}</span></div>
<p class="plain">เรื่อง <span class="fill">{{or .D.subject "` + blank + `"}}</span></p>
<p class="plain">เรียน <span class="fill">{{or .D.addressee "` + blank + `"}}</span></p>
<p>ข้าพเจ้า <span class="fill">{{or .D.applicant_name "` + blank + `"}}</span>
เลขประจำตัวประชาชน <span class="fill">{{or .D.id_card "` + blank + `"}}</span>
อยู่ที่ <span class="fill">{{or .D.address "` + blank + `"}}</span>
โทรศัพท์ <span class="fill">{{or .D.phone "` + blank + `"}}</span></p>
<p>มีความประสงค์ <span class="fill">{{or .D.details "` + blank + `"}}</span></p>
<p class="plain">เอกสารแนบ <span class="fill">{{or .D.attachments "-"}}</span></p>
<p>จึงเรียนมาเพื่อโปรดพิจารณา</p>
<div class="signs">
  <div></div>
  <div class="sign">ขอแสดงความนับถือ<br><br>ลงชื่อ ..............................ผู้ยื่นคำร้อง<br>( {{or .D.applicant_name "` + blank + `"}} )</div>
</div>
{{else}}
<h1>{{.Title}}</h1>
{{range .Fields}}<p class="plain">{{.Label}} <span class="fill">{{or (index $.D .Key) "` + blank + `"}}</span></p>
{{end}}
{{end}}
<div class="note">ร่างเอกสารจาก ThaiOne เลขที่ฟอร์ม {{.ID}} บันทึกเมื่อ {{.Submitted}} (ต้นแบบสาธิต ไม่ใช่เอกสารทางราชการ)</div>
</body>
</html>`
