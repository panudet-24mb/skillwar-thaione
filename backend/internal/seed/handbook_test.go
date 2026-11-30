package seed

import (
	"strings"
	"testing"
)

const header = "\ufeffid,สถานะ,กระทรวง,หน่วยงาน,กระบวนงาน,procedure_type_name,procedure_category_name,impact_type_name,procedure_id,ระยะเวลา (วัน),ค่าธรรมเนียม,จำนวนเอกสารหลักฐาน,criteria,แก้ไขล่าสุด\n"

func TestParseHandbookReadsMultilineCriteria(t *testing.T) {
	csvText := header +
		`a1,PUBLISHED,กระทรวงมหาดไทย,กรมการปกครอง,การขอมีบัตรประจำตัวประชาชน,ประเภท,หมวด,ผลกระทบ,p1,1,100,3,"บรรทัดแรก
บรรทัดสอง, มีจุลภาค",2023-06-30T13:15:58` + "\n" +
		`a2,PUBLISHED,กระทรวงการคลัง,กรมสรรพากร,การยื่นภาษี,ประเภท,หมวด,ผลกระทบ,p2,0.5,0,,-,2021-11-17T06:39:24` + "\n"

	result, err := ParseHandbook(strings.NewReader(csvText))
	if err != nil {
		t.Fatalf("ParseHandbook: %v", err)
	}
	if len(result.Entries) != 2 || result.Skipped != 0 {
		t.Fatalf("entries=%d skipped=%d, want 2 and 0", len(result.Entries), result.Skipped)
	}
	first := result.Entries[0]
	if first.Criteria != "บรรทัดแรก\nบรรทัดสอง, มีจุลภาค" {
		t.Errorf("criteria = %q", first.Criteria)
	}
	if first.ID != "a1" || first.Agency != "กรมการปกครอง" || first.Fee != 100 || first.DocCount != 3 {
		t.Errorf("unexpected first entry: %+v", first)
	}
	if !strings.Contains(first.SearchText, "การขอมีบัตรประจำตัวประชาชน") || !strings.Contains(first.SearchText, "บรรทัดสอง") {
		t.Errorf("search text missing name or criteria: %q", first.SearchText)
	}
	second := result.Entries[1]
	if second.Criteria != "" || second.DocCount != 0 || second.Days != 0.5 || second.UpdatedAt == nil {
		t.Errorf("unexpected second entry: %+v", second)
	}
}

func TestParseHandbookSkipsBrokenRowsAndCountsThem(t *testing.T) {
	csvText := header +
		`ok1,PUBLISHED,ก,ข,กระบวนงานที่ถูกต้อง,t,c,i,p,1,0,1,-,2021-11-17T06:39:24` + "\n" +
		`short,row,only` + "\n" +
		`bad-fee,PUBLISHED,ก,ข,ค่าธรรมเนียมเสีย,t,c,i,p,1,ไม่มี,1,-,2021-11-17T06:39:24` + "\n" +
		`,PUBLISHED,ก,ข,ไม่มี id,t,c,i,p,1,0,1,-,2021-11-17T06:39:24` + "\n"

	result, err := ParseHandbook(strings.NewReader(csvText))
	if err != nil {
		t.Fatalf("ParseHandbook: %v", err)
	}
	if len(result.Entries) != 1 || result.Skipped != 3 {
		t.Fatalf("entries=%d skipped=%d, want 1 and 3", len(result.Entries), result.Skipped)
	}
}

func TestParseHandbookRejectsMissingColumn(t *testing.T) {
	if _, err := ParseHandbook(strings.NewReader("id,name\n1,x\n")); err == nil {
		t.Fatal("expected an error for a CSV without the handbook columns")
	}
}
