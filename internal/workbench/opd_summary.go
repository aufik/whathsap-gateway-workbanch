package workbench

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
	"whatshap-gateway/internal/model"
)

const UnknownOPD = "OPD Belum Diketahui"

var opdReferencePrefix = regexp.MustCompile(`(?i)^ref\s*#\d+\s*[—–-]\s*`)

func summaryOPD(source string) string {
	source = strings.Join(strings.Fields(opdReferencePrefix.ReplaceAllString(strings.TrimSpace(source), "")), " ")
	switch strings.ToLower(source) {
	case "", "-", "''", "tidak diketahui", "unknown", "opd belum diketahui":
		return UnknownOPD
	}
	if strings.HasPrefix(strings.ToLower(source), "ref #") {
		return UnknownOPD
	}
	for _, prefix := range []string{"dinas", "badan", "kecamatan", "kelurahan", "sekretariat", "inspektorat", "satpol", "satuan polisi", "dpmptsp", "bappeda", "bpkad", "bkad", "kominfo", "disdukcapil", "disnaker", "rsud", "upt", "puskesmas"} {
		lower := strings.ToLower(source)
		if lower == prefix || strings.HasPrefix(lower, prefix+" ") {
			return source
		}
	}
	return UnknownOPD
}

// WriteCombinedOPDSummary counts each question once; sessions are not questions.
func combinedOPDRows(bank []model.TestRow, oob []model.OutOfBankRow, stress []model.StressTestRow) ([]model.TestRow, map[string][3]int) {
	rows := make([]model.TestRow, 0, len(bank)+len(oob)+len(stress))
	names := map[string]string{}
	counts := map[string][3]int{}
	add := func(opd, status string, source int) {
		opd = summaryOPD(opd)
		key := strings.ToLower(opd)
		if name, ok := names[key]; ok {
			opd = name
		} else {
			names[key] = opd
		}
		count := counts[opd]
		count[source]++
		counts[opd] = count
		rows = append(rows, model.TestRow{OPD: opd, ResultStatus: status})
	}
	for _, r := range bank {
		add(r.OPD, r.ResultStatus, 0)
	}
	for _, r := range oob {
		add(r.SourceRef, r.ResultStatus, 1)
	}
	for _, r := range stress {
		add("", r.ResultStatus, 2)
	}
	return rows, counts
}

func combinedOPDSummary(bank []model.TestRow, oob []model.OutOfBankRow, stress []model.StressTestRow, fileName string) model.OverallSummary {
	rows, _ := combinedOPDRows(bank, oob, stress)
	return buildBankSummary(rows, nil, fileName)
}

func WriteCombinedOPDSummary(f *excelize.File, bank []model.TestRow, oob []model.OutOfBankRow, stress []model.StressTestRow, fileName string) error {
	if err := RefreshStatusColors(f); err != nil {
		return err
	}
	rows, counts := combinedOPDRows(bank, oob, stress)
	if err := fillDashboardOPDSheet(f, rows, nil, fileName); err != nil {
		return err
	}
	for i, title := range []string{"Bank Pertanyaan", "Uji Diluar Bank", "Uji Stress AI"} {
		cell, _ := excelize.CoordinatesToCellName(8+i, 6)
		if err := f.SetCellValue(SheetDashboardOPD, cell, title); err != nil {
			return err
		}
	}
	sum := buildBankSummary(rows, nil, fileName)
	var totals [3]int
	for i, opd := range sum.ByOPD {
		for j, count := range counts[opd.OPD] {
			cell, _ := excelize.CoordinatesToCellName(8+j, 7+i)
			if err := f.SetCellValue(SheetDashboardOPD, cell, count); err != nil {
				return err
			}
			totals[j] += count
		}
	}
	for j, count := range totals {
		cell, _ := excelize.CoordinatesToCellName(8+j, 7+len(sum.ByOPD))
		if err := f.SetCellValue(SheetDashboardOPD, cell, count); err != nil {
			return err
		}
	}
	if err := f.SetColWidth(SheetDashboardOPD, "H", "J", 18); err != nil {
		return err
	}
	header, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"1E3A8A"}, Pattern: 1}, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(SheetDashboardOPD, "H6", "J6", header); err != nil {
		return err
	}
	for i := 0; i <= len(sum.ByOPD); i++ {
		row := 7 + i
		color := "F1F5F9"
		if i%2 == 1 {
			color = "FFFFFF"
		}
		if i == len(sum.ByOPD) {
			color = "DBEAFE"
		}
		style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: i == len(sum.ByOPD), Color: "0F172A"}, Fill: excelize.Fill{Type: "pattern", Color: []string{color}, Pattern: 1}, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"}})
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(SheetDashboardOPD, fmt.Sprintf("H%d", row), fmt.Sprintf("J%d", row), style); err != nil {
			return err
		}
		if i < len(sum.ByOPD) {
			labelStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Color: "0F172A", Size: 11}, Fill: excelize.Fill{Type: "pattern", Color: []string{color}, Pattern: 1}, Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}})
			if err != nil {
				return err
			}
			if err := f.SetCellStyle(SheetDashboardOPD, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), labelStyle); err != nil {
				return err
			}
			if err := f.SetRowHeight(SheetDashboardOPD, row, 48); err != nil {
				return err
			}
		}
	}
	if err := f.SetColWidth(SheetDashboardOPD, "B", "B", 48); err != nil {
		return err
	}
	if err := f.SetRowHeight(SheetDashboardOPD, 6, 34); err != nil {
		return err
	}
	// Separate metric labels from values to avoid narrow merged KPI cards.
	for _, span := range [][2]string{{"A4", "B4"}, {"F4", "G4"}} {
		if err := f.UnmergeCell(SheetDashboardOPD, span[0], span[1]); err != nil {
			return err
		}
	}
	for _, area := range []struct{ start, end, text string }{{"A1", "J1", "LAPORAN EVALUASI BOT WHATSAPP • REKAP OPD"}, {"A2", "J2", fmt.Sprintf("Seluruh pertanyaan sesuai filter | %d soal • %d dievaluasi • %d belum diuji | Live Chat terpisah", sum.Total, sum.Tested, sum.BelumDiuji)}} {
		if err := f.UnmergeCell(SheetDashboardOPD, area.start, "G"+area.start[1:]); err != nil {
			return err
		}
		if err := f.MergeCell(SheetDashboardOPD, area.start, area.end); err != nil {
			return err
		}
		if err := f.SetCellValue(SheetDashboardOPD, area.start, area.text); err != nil {
			return err
		}
	}
	for i, metric := range []struct{ label, value string }{{"TOTAL PERTANYAAN", fmt.Sprint(sum.Total)}, {"COCOK / LOLOS", fmt.Sprint(sum.Cocok)}, {"TIDAK / TINJAU", fmt.Sprint(sum.Tidak)}, {"BELUM DIUJI", fmt.Sprint(sum.BelumDiuji)}, {"KELULUSAN", fmt.Sprintf("%.1f%%", sum.AccuracyPct)}} {
		left, _ := excelize.ColumnNumberToName(i*2 + 1)
		right, _ := excelize.ColumnNumberToName(i*2 + 2)
		if err := f.MergeCell(SheetDashboardOPD, left+"4", right+"4"); err != nil {
			return err
		}
		if err := f.SetCellValue(SheetDashboardOPD, left+"4", metric.label+"\n"+metric.value); err != nil {
			return err
		}
		style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14, Color: "0F172A"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1}, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}})
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(SheetDashboardOPD, left+"4", right+"4", style); err != nil {
			return err
		}
	}
	if err := f.SetPanes(SheetDashboardOPD, &excelize.Panes{Freeze: true, YSplit: 6, TopLeftCell: "A7", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	return writeOPDConclusion(f, sum, LocalOPDConclusion(sum), "Lokal")
}

func LocalOPDConclusion(sum model.OverallSummary) string {
	text := fmt.Sprintf("Cakupan laporan: %d pertanyaan pada %d kelompok OPD. Sebanyak %d telah dievaluasi, %d Cocok, %d Tidak, dan %d belum diuji. Kelulusan evaluasi %.1f%% dihitung dari pertanyaan yang telah dievaluasi, bukan ukuran akurasi faktual seluruh layanan.", sum.Total, len(sum.ByOPD), sum.Tested, sum.Cocok, sum.Tidak, sum.BelumDiuji, sum.AccuracyPct)
	if sum.Total == 0 {
		return "Tidak ada pertanyaan yang memenuhi filter. Belum tersedia dasar untuk menyimpulkan performa layanan."
	}
	var priority model.OPDSummary
	for _, opd := range sum.ByOPD {
		if opd.Tidak > priority.Tidak {
			priority = opd
		}
	}
	if priority.Tidak > 0 {
		text += fmt.Sprintf(" Prioritas tinjauan: %s dengan %d hasil Tidak. Periksa balasan dan ketepatan evaluator sebelum menetapkan akar masalah.", priority.OPD, priority.Tidak)
	}
	if sum.BelumDiuji > 0 {
		text += " Selesaikan pertanyaan yang belum diuji sebelum finalisasi laporan."
	}
	text += " OPD yang belum diketahui perlu dipetakan oleh penanggung jawab. Rekap ini menggabungkan jenis pengujian berbeda; Live Chat dilaporkan terpisah."
	return text
}

func writeOPDConclusion(f *excelize.File, sum model.OverallSummary, text, engine string) error {
	row := 10 + len(sum.ByOPD)
	title := fmt.Sprintf("A%d", row)
	end := fmt.Sprintf("J%d", row)
	if err := f.MergeCell(SheetDashboardOPD, title, end); err != nil {
		return err
	}
	if err := f.SetCellValue(SheetDashboardOPD, title, "KESIMPULAN EKSEKUTIF • Engine: "+engine); err != nil {
		return err
	}
	style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF", Size: 12}, Fill: excelize.Fill{Type: "pattern", Color: []string{"1E3A8A"}, Pattern: 1}})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(SheetDashboardOPD, title, end, style); err != nil {
		return err
	}
	row++
	start := fmt.Sprintf("A%d", row)
	last := fmt.Sprintf("J%d", row+4)
	if err := f.MergeCell(SheetDashboardOPD, start, last); err != nil {
		return err
	}
	if err := f.SetCellStr(SheetDashboardOPD, start, text); err != nil {
		return err
	}
	style, err = f.NewStyle(&excelize.Style{Font: &excelize.Font{Color: "334155", Size: 11}, Fill: excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "top", Indent: 1}})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(SheetDashboardOPD, start, last, style); err != nil {
		return err
	}
	for r := row; r <= row+4; r++ {
		if err := f.SetRowHeight(SheetDashboardOPD, r, 28); err != nil {
			return err
		}
	}
	return nil
}
