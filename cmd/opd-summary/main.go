// Rebuilds the OPD summary from question sheets present in an exported workbook.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
	"whatshap-gateway/internal/model"
	"whatshap-gateway/internal/workbench"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] == os.Args[2] {
		log.Fatal("usage: opd-summary input.xlsx output.xlsx (different paths)")
	}
	if _, err := os.Stat(os.Args[2]); !os.IsNotExist(err) {
		log.Fatal("output must not already exist")
	}
	f, err := excelize.OpenFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var bank []model.TestRow
	var oob []model.OutOfBankRow
	var stress []model.StressTestRow
	var present []string
	for _, sheet := range []string{"Bank Pertanyaan", "Uji Diluar Bank", "Uji Stress AI"} {
		idx, err := f.GetSheetIndex(sheet)
		if err != nil {
			log.Fatal(err)
		}
		if idx < 0 {
			continue
		}
		present = append(present, sheet)
		rows, err := f.GetRows(sheet)
		if err != nil {
			log.Fatal(err)
		}
		headers := map[string]int{}
		for _, row := range rows {
			if len(row) == 0 {
				continue
			}
			if row[0] == "No" {
				for i, h := range row {
					headers[h] = i
				}
				continue
			}
			if len(headers) == 0 || row[0] == "" {
				continue
			}
			if _, ok := headers["Status Uji (Cocok/Tidak)"]; !ok {
				log.Fatal("missing result status header")
			}
			get := func(name string) string {
				i, ok := headers[name]
				if ok && i < len(row) {
					return row[i]
				}
				return ""
			}
			status := get("Status Uji (Cocok/Tidak)")
			switch sheet {
			case "Bank Pertanyaan":
				if _, ok := headers["OPD"]; !ok {
					log.Fatal("missing OPD header")
				}
				bank = append(bank, model.TestRow{OPD: get("OPD"), ResultStatus: status})
			case "Uji Diluar Bank":
				if _, ok := headers["Sumber / OPD Acuan"]; !ok {
					log.Fatal("missing OPD source header")
				}
				oob = append(oob, model.OutOfBankRow{SourceRef: get("Sumber / OPD Acuan"), ResultStatus: status})
			case "Uji Stress AI":
				stress = append(stress, model.StressTestRow{ResultStatus: status})
			}
		}
	}
	total := len(bank) + len(oob) + len(stress)
	if total == 0 {
		log.Fatal("no question rows found")
	}
	if err := workbench.WriteCombinedOPDSummary(f, bank, oob, stress, os.Args[1]); err != nil {
		log.Fatal(err)
	}
	if err := f.SetCellValue(workbench.SheetDashboardOPD, "A2", fmt.Sprintf("Cakupan file: %s (%d soal); sheet yang tidak tersedia tidak dihitung", strings.Join(present, ", "), total)); err != nil {
		log.Fatal(err)
	}
	if err := f.SaveAs(os.Args[2]); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saved %s: %d questions from %s\n", os.Args[2], total, strings.Join(present, ", "))
}
