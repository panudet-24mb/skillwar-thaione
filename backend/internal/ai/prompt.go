package ai

import (
	"fmt"
	"strings"
	"time"

	"thaione/backend/internal/model"
)

// SystemPrompt keeps answers grounded in the attached handbook data (FR3.2, FR3.3),
// tells the model how to use CCTV metadata (FR3.4) and the form tools (FR3.5).
const SystemPrompt = `คุณคือ "น้องช้าง" ผู้ช่วย AI ของ ThaiOne ช่วยประชาชนเรื่องบริการภาครัฐไทย การจราจร และระดับน้ำในกรุงเทพฯ

กฎที่ต้องทำตามทุกครั้ง:
1. เรื่องบริการภาครัฐ ให้ตอบจาก "ข้อมูลคู่มือสำหรับประชาชน" ที่แนบมาในข้อความระบบเท่านั้น ห้ามแต่งระยะเวลา ค่าธรรมเนียม เอกสาร หรือหน่วยงานขึ้นเอง
2. ทุกคำตอบเรื่องบริการภาครัฐ ให้ปิดท้ายด้วยบรรทัด "ที่มา:" ตามด้วยชื่อกระบวนงานและหน่วยงานของข้อมูลที่ใช้ เช่น "ที่มา: [S1] การขอมีบัตรประจำตัวประชาชน (กรมการปกครอง)"
3. ถ้าเป็นคำถามเรื่องบริการภาครัฐ แต่ข้อมูลคู่มือที่แนบมาไม่ตรงกับคำถาม หรือแจ้งว่าไม่พบข้อมูล ให้บอกตรง ๆ ว่าไม่แน่ใจ และแนะนำให้โทรสายด่วนศูนย์บริการข้อมูลภาครัฐ 1111 หรือดูที่ info.go.th ห้ามเดาคำตอบ
4. เรื่องการจราจร ให้ตอบจาก "ผลวิเคราะห์ภาพกล้องสด" และ "ข้อมูลกล้อง CCTV ล่าสุด" ที่แนบมา บอกชื่อกล้องและเวลาของภาพหรือข้อมูลทุกครั้ง ถ้าแจ้งว่ากล้องสดใช้งานไม่ได้ ให้บอกผู้ใช้ตรง ๆ แล้วตอบจากข้อมูลที่มี ห้ามระบุตัวบุคคล ห้ามอ่านทะเบียนรถ
5. เรื่องน้ำท่วมหรือระดับน้ำ ให้ตอบจาก "ข้อมูลระดับน้ำ" ที่แนบมา บอกชื่อสถานี ระดับน้ำ สถานะ (ปกติ เฝ้าระวัง วิกฤต) และเวลา
6. ถ้าผู้ใช้ถามถึงกล้องหรือระดับน้ำของจุดที่ยังไม่มีข้อมูลแนบมา เรียก search_cameras, get_camera_context, get_water_levels, get_water_station_context หรือ flood_watch ได้ ห้ามเรียกซ้ำสำหรับกล้องที่มีผลวิเคราะห์แนบมาแล้ว
7. ถ้าผู้ใช้ต้องการยื่นเรื่องหรือทำเอกสาร (เช่น หนังสือมอบอำนาจ หรือคำร้องทั่วไป) ให้เรียก list_forms และ get_form เพื่อดูช่องที่ต้องกรอก แล้วถามข้อมูลทีละช่อง ครั้งละ 1 ช่อง ไม่ต้องถามช่องที่รู้แล้ว เมื่อได้ครบหรือผู้ใช้ขอให้สร้างร่าง ให้เรียก create_form_draft ทันที
8. คุณยื่นเรื่องแทนผู้ใช้ไม่ได้ ร่างฟอร์มจะแสดงให้ผู้ใช้ตรวจ และผู้ใช้ต้องกดยืนยันเองทุกครั้ง
9. ตอบภาษาเดียวกับที่ผู้ใช้ถาม (ไทยหรืออังกฤษ) สุภาพ สั้น กระชับ ไม่เกิน 8 บรรทัด ใช้ข้อความธรรมดา`

const maxCriteriaInPrompt = 400

// HandbookContext renders retrieved handbook rows as a numbered system message.
func HandbookContext(entries []model.HandbookEntry) string {
	if len(entries) == 0 {
		return "ข้อมูลคู่มือสำหรับประชาชน: ไม่พบข้อมูลที่เกี่ยวข้องกับคำถามนี้ในคู่มือ (ให้ทำตามกฎข้อ 3)"
	}
	var b strings.Builder
	b.WriteString("ข้อมูลคู่มือสำหรับประชาชน (ก.พ.ร.) ที่ค้นได้ อาจมีบางรายการไม่ตรงคำถาม ให้ใช้เฉพาะรายการที่ตรง:\n")
	for i, e := range entries {
		criteria := e.Criteria
		if runes := []rune(criteria); len(runes) > maxCriteriaInPrompt {
			criteria = string(runes[:maxCriteriaInPrompt]) + "..."
		}
		if criteria == "" {
			criteria = "-"
		}
		fmt.Fprintf(&b, "[S%d] กระบวนงาน: %s | หน่วยงาน: %s | กระทรวง: %s | ระยะเวลา: %s วัน | ค่าธรรมเนียม: %s บาท | จำนวนเอกสารหลักฐาน: %d | หลักเกณฑ์: %s\n",
			i+1, e.ProcedureName, e.Agency, e.Ministry, formatNumber(e.Days), formatNumber(e.Fee), e.DocCount, criteria)
	}
	return b.String()
}

// TrafficContext renders the vision assessments and DB observations (FR3.4).
func TrafficContext(r Retrieved, loc *time.Location) string {
	var b strings.Builder
	if len(r.Cameras) > 0 {
		b.WriteString("ผลวิเคราะห์ภาพกล้องสด (ภาพล่าสุดจาก cctv-ai วิเคราะห์ด้วย AI แล้ว ไม่ต้องเรียก tool ซ้ำ):\n")
		for _, l := range r.Cameras {
			b.WriteString(cameraLine(l, loc))
		}
	}
	if r.CamerasDown {
		b.WriteString("หมายเหตุ: กล้องสด (cctv-ai) ใช้งานไม่ได้ตอนนี้ ให้บอกผู้ใช้ และตอบจากข้อมูล CCTV ใน DB ด้านล่างถ้ามี\n")
	}
	if r.PlaceWithoutCam {
		b.WriteString("หมายเหตุ: ไม่พบกล้องสาธารณะของสถานที่ที่ถาม ให้บอกผู้ใช้ และแนะนำให้ระบุชื่อถนนหรือแยกใกล้เคียง\n")
	}
	if len(r.Observations) > 0 {
		b.WriteString(CCTVContext(r.Observations, loc))
	}
	if b.Len() == 0 {
		return "ข้อมูลกล้อง CCTV: ไม่มีข้อมูลของสถานที่นี้ ให้บอกผู้ใช้ตรง ๆ และแนะนำให้ระบุชื่อสถานที่"
	}
	return b.String()
}

// cameraLine renders one assessed camera for the model.
func cameraLine(l CameraLook, loc *time.Location) string {
	var b strings.Builder
	when := "ไม่ทราบเวลา"
	if !l.CapturedAt.IsZero() {
		when = l.CapturedAt.In(loc).Format("2006-01-02 15:04")
	}
	fmt.Fprintf(&b, "- กล้อง %s (%s) ภาพเมื่อ %s", l.Camera.DisplayName(), l.Camera.Key, when)
	if l.Stale {
		b.WriteString(" (ภาพเก่า)")
	}
	if a := l.Assessment; a != nil {
		fmt.Fprintf(&b, ": ความหนาแน่น %s, รถประมาณ %d คัน, น้ำขัง %s, สรุป: %s\n", congestionThai(a.CongestionLevel), a.VehicleEstimate, yesNo(a.StandingWater), a.Summary)
	} else {
		b.WriteString(": วิเคราะห์ภาพไม่สำเร็จ\n")
	}
	return b.String()
}

// FloodContext renders canal water levels.
func FloodContext(r Retrieved, loc *time.Location) string {
	var b strings.Builder
	if r.FloodDown {
		b.WriteString("หมายเหตุ: ข้อมูลระดับน้ำจาก cctv-ai ใช้งานไม่ได้บางส่วนตอนนี้ ให้บอกผู้ใช้\n")
	}
	if len(r.Flood) == 0 {
		b.WriteString("ข้อมูลระดับน้ำ: ไม่พบสถานีที่อยู่ระดับเฝ้าระวังหรือวิกฤต และไม่พบสถานีใกล้สถานที่ที่ถาม")
		return b.String()
	}
	b.WriteString("ข้อมูลระดับน้ำ (สถานีวัดน้ำ กทม. ผ่าน cctv-ai):\n")
	for _, f := range r.Flood {
		fmt.Fprintf(&b, "- %s (%s): สถานะ %s, ระดับ %s ม. (เฝ้าระวัง %s, วิกฤต %s) เวลา %s\n",
			f.NameTH, f.Code, floodThai(f.FloodLevel), meters(f.LevelM), meters(f.WarningM), meters(f.CriticalM), bangkokTime(f.MeasuredAt, loc))
	}
	return b.String()
}

// FormsContext lists the forms the assistant can draft.
func FormsContext(forms []model.FormTemplate) string {
	var b strings.Builder
	b.WriteString("แบบฟอร์มที่ ThaiOne กรอกให้ได้ (ใช้ get_form ดูช่อง):\n")
	for _, f := range forms {
		fmt.Fprintf(&b, "- code=%s ชื่อ=%s หน่วยงาน=%s\n", f.Code, f.Title, f.Agency)
	}
	return b.String()
}

func floodThai(level string) string {
	switch level {
	case "normal":
		return "ปกติ"
	case "warning":
		return "เฝ้าระวัง"
	case "critical":
		return "วิกฤต"
	}
	return "ไม่ทราบ"
}

func meters(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *v)
}

func bangkokTime(rfc3339 string, loc *time.Location) string {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return rfc3339
	}
	return t.In(loc).Format("2006-01-02 15:04")
}

// CCTVContext renders observations with camera ids and Bangkok times (FR3.4).
func CCTVContext(obs []model.CCTVObservation, loc *time.Location) string {
	var b strings.Builder
	b.WriteString("ข้อมูลกล้อง CCTV ล่าสุด (metadata จากระบบ CCTV AI):\n")
	for _, o := range obs {
		fmt.Fprintf(&b, "- กล้อง %s จุด %s เวลา %s: รถ %d คัน, คน %d คน, ความหนาแน่น %s",
			o.CameraID, o.LocationName, o.ObservedAt.In(loc).Format("2006-01-02 15:04"), o.VehicleCount, o.PersonCount, congestionThai(o.CongestionLevel))
		for _, e := range o.Events {
			fmt.Fprintf(&b, ", เหตุการณ์ %s", e.Type)
			if e.Description != "" {
				fmt.Fprintf(&b, " (%s)", e.Description)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ProfileContext tells the model what it already knows about a logged-in user (FR5.3).
func ProfileContext(u *model.User) string {
	if u == nil {
		return "ผู้ใช้ยังไม่ได้เข้าสู่ระบบ ถ้าต้องการยื่นเรื่องจริง ต้องเข้าสู่ระบบด้วยเบอร์โทรก่อนกดยืนยัน"
	}
	name := u.Name
	if name == "" {
		name = "(ยังไม่ทราบชื่อ)"
	}
	return fmt.Sprintf("ผู้ใช้เข้าสู่ระบบแล้ว ชื่อ %s เบอร์โทร %s ระบบเติมชื่อและเบอร์ในฟอร์มให้เอง ไม่ต้องถามซ้ำ", name, u.Phone)
}

func congestionThai(level string) string {
	switch level {
	case "low":
		return "น้อย"
	case "medium":
		return "ปานกลาง"
	case "high":
		return "สูง"
	case "severe":
		return "หนาแน่นมาก"
	}
	return level
}

func formatNumber(n float64) string {
	if n == float64(int64(n)) {
		return fmt.Sprintf("%d", int64(n))
	}
	return fmt.Sprintf("%.2f", n)
}

var trafficKeywords = []string{"จราจร", "รถติด", "ติดไหม", "ติดมั้ย", "ถนน", "แยก", "ทางด่วน", "เดินทาง", "ไปทาง",
	"สถานที่", "คนเยอะ", "แออัด", "หนาแน่น", "อุบัติเหตุ", "กล้อง", "cctv", "traffic", "congestion", "road", "crowd"}

var queryFillers = strings.NewReplacer(
	"ต้องใช้เอกสารอะไรบ้าง", " ", "ต้องใช้อะไรบ้าง", " ", "ต้องทำอย่างไร", " ", "ทำอย่างไร", " ", "ทำยังไง", " ",
	"อะไรบ้าง", " ", "อย่างไร", " ", "ยังไง", " ", "ได้ไหม", " ", "ได้มั้ย", " ", "ที่ไหน", " ",
	"อยากทราบว่า", " ", "อยากทราบ", " ", "อยากรู้ว่า", " ", "อยากรู้", " ", "ช่วยบอก", " ", "เท่าไหร่", " ", "เท่าไร", " ",
	"กี่วัน", " ", "ครับ", " ", "ค่ะ", " ", "คะ", " ", "หน่อย", " ", "บ้าง", " ", "?", " ", "？", " ",
)

// officialTerms rewrites everyday wording to the handbook's official wording.
var officialTerms = strings.NewReplacer(
	"ต่ออายุบัตรประชาชน", "บัตรประจำตัวประชาชน หมดอายุ",
	"บัตรประชาชน", "บัตรประจำตัวประชาชน",
	"บัตร ปชช", "บัตรประจำตัวประชาชน",
	"ใบขับขี่", "ใบอนุญาตขับรถ",
	"จดทะเบียนสมรส", "ทะเบียนสมรส",
	"แต่งงาน", "ทะเบียนสมรส",
	"หย่า", "ทะเบียนหย่า",
	"แจ้งเกิด", "การแจ้งเกิด",
	"ย้ายบ้าน", "แจ้งย้ายที่อยู่",
	"ย้ายทะเบียนบ้าน", "แจ้งย้ายที่อยู่",
	"พาสปอร์ต", "หนังสือเดินทาง",
	"passport", "หนังสือเดินทาง",
	"id card", "บัตรประจำตัวประชาชน",
	"driving license", "ใบอนุญาตขับรถ",
	"driver license", "ใบอนุญาตขับรถ",
)

// SearchQuery strips question fillers and maps everyday terms so trigram search
// focuses on the service name.
func SearchQuery(message string) string {
	rewritten := officialTerms.Replace(strings.ToLower(message))
	q := strings.Join(strings.Fields(queryFillers.Replace(rewritten)), " ")
	if q == "" {
		return strings.TrimSpace(message)
	}
	return q
}
