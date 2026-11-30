package workbench

import (
	"github.com/xuri/excelize/v2"
	"testing"
)

func TestRefreshStatusColors(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	wrong, err := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FEE2E2"}}, Alignment: &excelize.Alignment{WrapText: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, sheet := range []string{"Bank Pertanyaan", "Uji Diluar Bank", "Uji Stress AI"} {
		if _, err := f.NewSheet(sheet); err != nil {
			t.Fatal(err)
		}
		f.SetCellValue(sheet, "B2", "Status Uji (Cocok/Tidak)")
		for i, status := range []string{"Cocok", "Tidak", ""} {
			row := i + 3
			a, _ := excelize.CoordinatesToCellName(1, row)
			b, _ := excelize.CoordinatesToCellName(2, row)
			f.SetCellValue(sheet, a, i+1)
			f.SetCellValue(sheet, b, status)
			f.SetCellStyle(sheet, b, b, wrong)
		}
	}
	if err := RefreshStatusColors(f); err != nil {
		t.Fatal(err)
	}
	for _, sheet := range []string{"Bank Pertanyaan", "Uji Diluar Bank", "Uji Stress AI"} {
		for cell, want := range map[string]string{"B3": "DCFCE7", "B4": "FEE2E2", "B5": "F1F5F9"} {
			id, _ := f.GetCellStyle(sheet, cell)
			style, err := f.GetStyle(id)
			if err != nil || len(style.Fill.Color) != 1 || style.Fill.Color[0] != want || !style.Alignment.WrapText {
				t.Fatalf("%s %s: %+v, %v", sheet, cell, style, err)
			}
		}
		rules, err := f.GetConditionalFormats(sheet)
		if err != nil || len(rules["B3:B5"]) != 3 {
			t.Fatalf("dynamic rules missing: %v %v", rules, err)
		}
	}
}
