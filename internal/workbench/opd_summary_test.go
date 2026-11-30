package workbench

import (
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"whatshap-gateway/internal/model"
)

func TestCombinedOPDSummary(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	err := WriteCombinedOPDSummary(f,
		[]model.TestRow{{OPD: "Dinas A", ResultStatus: "Cocok"}},
		[]model.OutOfBankRow{{SourceRef: "Ref #17 — dinas a", ResultStatus: "Tidak"}, {SourceRef: "DPMPTSP"}, {SourceRef: ""}},
		[]model.StressTestRow{{ResultStatus: "Cocok"}}, "test.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if idx, err := f.GetSheetIndex("Grafik OPD"); err != nil || idx < 0 {
		t.Fatalf("separate chart sheet missing: %v", err)
	}
	for cell, want := range map[string]string{"B7": "Dinas A", "C7": "2", "H7": "1", "I7": "1", "B8": "DPMPTSP", "C8": "1", "B9": UnknownOPD, "C9": "2", "J9": "1", "C10": "5", "D10": "2", "E10": "1", "F10": "2"} {
		got, err := f.GetCellValue(SheetDashboardOPD, cell)
		if err != nil || got != want {
			t.Errorf("%s = %q, want %q (%v)", cell, got, want, err)
		}
	}
}

func TestCombinedSummaryFilteredSources(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	filter := ExportFilter{DateFrom: time.UnixMilli(2000), ResultStatus: "Cocok"}
	bank := []model.TestRow{{OPD: "A", ResultStatus: "Cocok", Metrics: model.RowHumanMetrics{TestedAt: 1000}}}
	oob := []model.OutOfBankRow{{SourceRef: "DPMPTSP", ResultStatus: "Cocok", Metrics: model.RowHumanMetrics{TestedAt: 3000}}}
	stress := []model.StressTestRow{{ResultStatus: "Tidak", Metrics: model.RowHumanMetrics{TestedAt: 3000}}}
	if err := WriteCombinedOPDSummary(f, filterBankRows(bank, filter), filterOOBRows(oob, filter), filterStressRows(stress, filter), "test"); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.GetCellValue(SheetDashboardOPD, "C8"); got != "1" {
		t.Fatalf("filtered total = %s", got)
	}
}

func TestSummaryUnknownSource(t *testing.T) {
	for _, source := range []string{"", "-", "Ref #17", "Pertanyaan umum", "Tidak diketahui"} {
		if got := summaryOPD(source); got != UnknownOPD {
			t.Errorf("source %q: %q", source, got)
		}
	}
}
