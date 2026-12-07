package livechat

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestResolveCivicCase(t *testing.T) {
	preview := randomCases[0]
	type testCase struct {
		name   string
		title  string
		report string
		want   CivicCase
	}
	tests := []testCase{
		{name: "empty pair uses preview", want: preview},
		{name: "blank pair uses preview", title: " \t", report: "\n", want: preview},
		{
			name: "custom title", title: "Air bersih terganggu",
			want: CivicCase{Title: "Air bersih terganggu", ReportText: "Saya ingin melaporkan permasalahan terkait Air bersih terganggu. Mohon ditindaklanjuti."},
		},
		{
			name: "report only", report: "  Air bersih\n tidak mengalir.  ",
			want: CivicCase{Title: "Air bersih tidak mengalir.", ReportText: "  Air bersih\n tidak mengalir.  "},
		},
		{
			name: "manual pair unchanged", title: "  Judul manual  ", report: "  Isi manual\n",
			want: CivicCase{Title: "  Judul manual  ", ReportText: "  Isi manual\n"},
		},
		{
			name: "legacy title is manual", title: "Live Chat 03 Dec 12:00", report: "Laporan manual",
			want: CivicCase{Title: "Live Chat 03 Dec 12:00", ReportText: "Laporan manual"},
		},
	}
	for _, c := range randomCases {
		tests = append(tests, testCase{
			name: "known title " + c.Title, title: " " + strings.ToUpper(c.Title) + " ",
			want: CivicCase{Title: " " + strings.ToUpper(c.Title) + " ", ReportText: c.ReportText},
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveCivicCase(tt.title, tt.report, preview)
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if again := ResolveCivicCase(got.Title, got.ReportText, randomCases[1]); again != got {
				t.Fatalf("resolved facts changed with another preview: %+v -> %+v", got, again)
			}
		})
	}
}

func TestResolveCivicCaseLongReport(t *testing.T) {
	report := strings.Repeat("\u00e9", 81)
	got := ResolveCivicCase("", report, randomCases[0])
	if got.Title != strings.Repeat("\u00e9", 80)+"..." || !utf8.ValidString(got.Title) {
		t.Fatalf("title must be short and valid UTF-8: %q", got.Title)
	}
	if got.ReportText != report {
		t.Fatal("manual report was changed")
	}
}
