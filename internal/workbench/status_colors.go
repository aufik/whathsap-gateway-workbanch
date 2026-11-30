package workbench

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// RefreshStatusColors preserves cell layout while replacing stale result colors.
func RefreshStatusColors(f *excelize.File) error {
	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil {
			return err
		}
		statusCol, headerRow := -1, -1
		for i, row := range rows {
			for j, value := range row {
				if value == "Status Uji (Cocok/Tidak)" {
					statusCol, headerRow = j, i
					break
				}
			}
			if statusCol >= 0 {
				break
			}
		}
		if statusCol < 0 {
			continue
		}
		col, _ := excelize.ColumnNumberToName(statusCol + 1)
		cache := map[string]int{}
		for i := headerRow + 1; i < len(rows); i++ {
			if len(rows[i]) == 0 || strings.TrimSpace(rows[i][0]) == "" {
				continue
			}
			value := ""
			if statusCol < len(rows[i]) {
				value = strings.TrimSpace(rows[i][statusCol])
			}
			bg, fg := "F1F5F9", "475569"
			switch value {
			case "Cocok":
				bg, fg = "DCFCE7", "166534"
			case "Tidak":
				bg, fg = "FEE2E2", "991B1B"
			case "", "Belum Diuji":
			default:
				continue
			}
			cell := fmt.Sprintf("%s%d", col, i+1)
			old, err := f.GetCellStyle(sheet, cell)
			if err != nil {
				return err
			}
			key := fmt.Sprintf("%d/%s", old, bg)
			styleID, ok := cache[key]
			if !ok {
				style, err := f.GetStyle(old)
				if err != nil {
					return err
				}
				style.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bg}}
				if style.Font == nil {
					style.Font = &excelize.Font{}
				}
				style.Font.Color = fg
				style.Font.Bold = true
				styleID, err = f.NewStyle(style)
				if err != nil {
					return err
				}
				cache[key] = styleID
			}
			if err := f.SetCellStyle(sheet, cell, cell, styleID); err != nil {
				return err
			}
		}
		if len(rows) > headerRow+1 {
			rangeRef := fmt.Sprintf("%s%d:%s%d", col, headerRow+2, col, len(rows))
			if err := f.UnsetConditionalFormat(sheet, rangeRef); err != nil {
				return err
			}
			var rules []excelize.ConditionalFormatOptions
			for _, item := range []struct{ value, bg, fg string }{{"Cocok", "DCFCE7", "166534"}, {"Tidak", "FEE2E2", "991B1B"}, {"", "F1F5F9", "475569"}} {
				id, err := f.NewConditionalStyle(&excelize.Style{Font: &excelize.Font{Color: item.fg, Bold: true}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{item.bg}}})
				if err != nil {
					return err
				}
				rules = append(rules, excelize.ConditionalFormatOptions{Type: "formula", Criteria: fmt.Sprintf(`%s%d="%s"`, col, headerRow+2, item.value), Format: &id, StopIfTrue: true})
			}
			if err := f.SetConditionalFormat(sheet, rangeRef, rules); err != nil {
				return err
			}
		}
	}
	return nil
}
