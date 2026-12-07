package livechat

import "testing"

func TestDetectQuestionKindTable(t *testing.T) {
	cases := []struct {
		in   string
		want QuestionKind
	}{
		{"Silakan isi nama lengkap Anda.", KindNama},
		{"Siapa nama pengadu ya?", KindNama},
		{"Mohon isi laporan pengaduan Anda.", KindIsiLaporan},
		{"Silakan tuliskan aduan yang ingin dilaporkan.", KindIsiLaporan},
		{"Tanggal kejadian (format: YYYY-MM-DD)?", KindTanggal},
		{"Kapan kejadian itu terjadi?", KindTanggal},
		{"Alamat kejadian lengkap?", KindAlamat},
		{"Dimana alamat lengkapnya?", KindAlamat},
		{"Silakan kirim titik lokasi atau koordinat.", KindTitikLokasi},
		{"Bisa share lokasi kejadian?", KindTitikLokasi},
		{"Mohon unggah bukti foto lokasi.", KindBerkas},
		{"Silakan lampirkan dokumen pendukung.", KindBerkas},
		{"Apakah Anda ingin membatalkan pengaduan saat ini?", KindBatalKonfirmasi},
		{"Jika ingin mendapatkan info, apakah ingin membatalkan pengaduan?", KindBatalKonfirmasi},
		{"*Mohon* sebutkan secara singkat masalah layanan publik yang ingin Anda adukan, misalnya *Lampu jalan mati* atau *Jalan berlubang* *.*", KindJudulLaporan},
		{"*Maaf*, *Judul Laporan* wajib diisi dan belum bisa dilewati. Anda ingin mengadukan tentang apa? *.*", KindJudulLaporan},
		{"*Apa* isi kejadiannya? *.*", KindIsiLaporan},
		{"*Maaf*, *Isi Laporan / Pengaduan* wajib diisi dan belum bisa dilewati. Apa isi kejadiannya? *.*", KindIsiLaporan},
		{"Sesi layanan Anda sebelumnya sudah berakhir ya. Untuk mulai lagi, silakan chat nomor resmi Pemko Medan dulu", KindMenuAwal},
		{"Apakah Anda ingin mengirim pengaduan sekarang? ya/tidak", KindKonfirmasi},
		{"Konfirmasi data sudah benar?", KindKonfirmasi},
		{"Halo kak, ada yang bisa dibantu?", KindLainnya},
		{"", KindUnknown},
	}
	for _, c := range cases {
		if got := DetectQuestionKind(c.in); got != c.want {
			t.Fatalf("Detect(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDetectSpecificityWins(t *testing.T) {
	// Message mentions both "pengaduan" and "nama lengkap"; name wins.
	got := DetectQuestionKind("Silakan isi nama lengkap untuk pengaduan ini")
	if got != KindNama {
		t.Fatalf("expected KindNama (more specific), got %q", got)
	}
	// Message mentions "pengaduan" and "tanggal kejadian"; date wins.
	got = DetectQuestionKind("Untuk kelengkapan pengaduan, isi tanggal kejadian")
	if got != KindTanggal {
		t.Fatalf("expected KindTanggal, got %q", got)
	}
}

func TestIsDoneSignals(t *testing.T) {
	cases := map[string]bool{
		"Pengaduan Anda telah kami terima. Nomor tiket #385692": true,
		"Laporan anda telah kami terima, terima kasih":          true,
		"Pengaduan berhasil dikirim ke dinas terkait":           true,
		"Nomor tiket Anda adalah #4821":                         true, // 4 digits also caught by direct
		"Tiket Anda #385692 sudah masuk":                        true,
		"Silakan isi nama lengkap":                              false,
		"Mohon unggah bukti foto":                               false,
	}
	for text, want := range cases {
		gotDone, reason := IsDone(text)
		if gotDone != want {
			t.Fatalf("IsDone(%q) = %v (reason=%q), want %v", text, gotDone, reason, want)
		}
		if gotDone && reason == "" {
			t.Fatalf("IsDone(%q) returned true with empty reason", text)
		}
	}

	// Guard against bot cancellation message containing "diterima"
	cancelMsg := "*Baik*, pengaduan sudah kami batalkan ya *.* Pengaduan diterima dan diverifikasi."
	if done, _ := IsDone(cancelMsg); done {
		t.Fatalf("IsDone must be false when cancellation is signaled, got true")
	}
	if cancelled, _ := IsCancelled(cancelMsg); !cancelled {
		t.Fatalf("IsCancelled must be true for cancelled message")
	}
}

func TestExtractTicket(t *testing.T) {
	cases := map[string]string{
		"Nomor tiket #385692":                "385692",
		"tiket anda # 12345 sudah masuk":     "12345",
		"#1234":                              "", // 4 digits under minimum
		"#9999999":                           "", // 7 digits over maximum
		"tidak ada tiket":                    "",
		"#123456":                            "",
		"Ringkasan aduan\n# 171158":          "",
		"Nomor aduan: ADU-20261125-A1B2":     "ADU-20261125-A1B2",
		"*Tiket*: \u200b`adu-20261125-a1b2`": "ADU-20261125-A1B2",
		"Nomor tiket #385692\n# 171158\nAduan Anda kami terima. ADU-20261125-Z9X8\n# 171159": "ADU-20261125-Z9X8",
		"ADU-2026112-A1B2":  "",
		"ADU-20261125-":     "",
		"XADU-20261125-ABC": "",
	}
	for in, want := range cases {
		if got := ExtractTicket(in); got != want {
			t.Fatalf("ExtractTicket(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectSamplePromptsWithoutPrematureDone(t *testing.T) {
	cases := []struct {
		text string
		want QuestionKind
	}{
		{"Apa topik laporan yang ingin Anda sampaikan?", KindJudulLaporan},
		{"*Apa* topik laporan Anda hari ini?\u200b", KindJudulLaporan},
		{"Apa yang sedang Anda laporkan hari ini?", KindJudulLaporan},
		{"Apa yang terjadi di lokasi tersebut dan sejak kapan kondisi ini berlangsung?", KindIsiLaporan},
		{"Mohon jelaskan urutan kejadian dan kondisi terkini.", KindIsiLaporan},
		{"Mohon jelaskan *urutan kejadian*\u200b dan _kondisi terkini_.", KindIsiLaporan},
		{"Format tanggalnya belum bisa kami baca. Mohon tulis ulang tanggalnya.", KindTanggal},
		{"*Format tanggalnya*\u200b belum bisa kami baca. Gunakan YYYY-MM-DD.", KindTanggal},
		{"Di lokasi mana kejadian tersebut berlangsung?", KindAlamat},
		{"Alamat kejadiannya di mana?", KindAlamat},
		{"*Alamat kejadiannya*\u200b di mana?", KindAlamat},
		{"Baik, detail kejadian dan alamat sudah kami catat. Boleh diinfokan nama Anda?", KindNama},
		{"Berikut ringkasan aduan Anda: pekerjaan belum selesai dan bantuan belum diterima. Apakah sudah sesuai untuk dikirim?\n# 171158", KindKonfirmasi},
		{"*Ringkasan aduan*\u200b: Aduan telah kami catat. Apakah sudah benar?", KindKonfirmasi},
		{"Ringkasan aduan: Aduan Anda kami terima. Nomor tiket ADU-20261125-A1B2. Apakah sudah sesuai untuk dikirim?", KindKonfirmasi},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			if got := DetectQuestionKind(c.text); got != c.want {
				t.Fatalf("Detect(%q) = %q, want %q", c.text, got, c.want)
			}
			if done, reason := IsDone(c.text); done || reason != "" {
				t.Fatalf("prompt must not finish session: done=%v reason=%q", done, reason)
			}
		})
	}
}

func TestIsDoneSampleCompletion(t *testing.T) {
	cases := map[string]string{
		"Aduan Anda kami terima. Terima kasih.":                             "aduan anda kami terima",
		"*Aduan Anda*\u200b kami terima. Nomor aduan: `ADU-20261125-A1B2`.": "aduan anda kami terima",
		"Baik, aduan telah kami catat.":                                     "aduan telah kami catat",
		"*Aduan*\u200b telah kami catat. Silakan simpan nomor aduan Anda.":  "aduan telah kami catat",
	}
	for text, want := range cases {
		if done, reason := IsDone(text); !done || reason != want {
			t.Fatalf("IsDone(%q) = %v, %q; want true, %q", text, done, reason, want)
		}
	}
	for _, text := range []string{
		"Pekerjaan belum selesai, bantuan belum diterima, dan foto belum terkirim.",
		"Detail kejadian dan alamat sudah kami catat. Boleh diinfokan nama Anda?",
		"Apakah Anda ingin mengirim aduan? Aduan Anda kami terima setelah dikirim.",
		"Ringkasan aduan: Aduan telah kami catat. Nomor aduan: ADU-20261125-A1B2. Apakah sudah sesuai untuk dikirim?",
		"Pengaduan sudah kami batalkan. Aduan telah kami catat.",
	} {
		if done, reason := IsDone(text); done || reason != "" {
			t.Fatalf("IsDone(%q) = %v, %q; want false, empty reason", text, done, reason)
		}
	}
}

func TestExtractTicketEngineFallback(t *testing.T) {
	// Match the engine's last-bubble-first extraction without a database fixture.
	bubbles := []string{
		"Nomor tiket #385692",
		"Berikut ringkasan aduan Anda. Apakah sudah sesuai untuk dikirim?\n# 171158",
		"Nomor aduan: *ADU-20261125-A1B2*\u200b",
		"Aduan Anda kami terima.\n# 171159",
	}
	ticket := ExtractTicket(bubbles[len(bubbles)-1])
	if ticket != "" {
		t.Fatalf("last bubble marker must not suppress excerpt fallback, got %q", ticket)
	}
	ticket = ExtractTicket(LastNExcerpt(bubbles, len(bubbles)))
	if ticket != "ADU-20261125-A1B2" {
		t.Fatalf("excerpt ticket = %q, want ADU-20261125-A1B2", ticket)
	}
}

func TestLastNExcerpt(t *testing.T) {
	bodies := []string{"pembuka", "", "tanya nama", "jawab", "tiket #385692"}
	got := LastNExcerpt(bodies, 3)
	want := "tanya nama\njawab\ntiket #385692"
	if got != want {
		t.Fatalf("LastNExcerpt = %q, want %q", got, want)
	}
	if got := LastNExcerpt(nil, 3); got != "" {
		t.Fatalf("empty input should yield empty string, got %q", got)
	}
}

func TestNormalizeForDetectHandlesUnicode(t *testing.T) {
	// Em-dash + curly quote are normalised; whitespace collapses.
	in := "Pengaduan\u2014\u201cberhasil\u201d   diterima"
	if got := NormalizeForDetect(in); got != `pengaduan-"berhasil" diterima` {
		t.Fatalf("got %q", got)
	}
}

// TestDetectBotGreetingAsIsiLaporan covers the real Pemko Medan phrasing
// captured during the manual smoke test.
func TestDetectBotGreetingAsIsiLaporan(t *testing.T) {
	cases := []string{
		"*Baik*, kami bantu. Boleh dijelaskan lebih dulu kejadian atau masalah yang ingin disampaikan?",
		"Boleh dijelaskan lebih dulu kejadian yang ingin disampaikan?",
		"Silakan jelaskan masalah yang ingin disampaikan.",
	}
	for _, c := range cases {
		if got := DetectQuestionKind(c); got != KindIsiLaporan {
			t.Fatalf("Detect(%q) = %q, want isi_laporan", c, got)
		}
	}
}

func TestNextFallbackEscalates(t *testing.T) {
	got := []QuestionKind{NextFallback(0), NextFallback(1), NextFallback(2), NextFallback(3), NextFallback(4)}
	want := []QuestionKind{KindIsiLaporan, KindNama, KindTanggal, KindAlamat, KindTitikLokasi}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("NextFallback(%d)=%q, want %q", i, got[i], want[i])
		}
	}
	if NextFallback(99) != KindLainnya {
		t.Fatalf("NextFallback exhausted should return KindLainnya")
	}
}

// TestDetectRealBotPhrases uses the exact strings the Pemko Medan bot sent
// during the manual WA smoke test so regressions in the classifier surface
// before another live run is attempted.
func TestDetectRealBotPhrases(t *testing.T) {
	cases := []struct {
		text string
		want QuestionKind
	}{
		{"*Baik*, kami bantu. Boleh dijelaskan lebih dulu kejadian atau masalah yang ingin disampaikan?", KindIsiLaporan},
		{"*Apakah* Anda ingin membuat pengaduan mengenai hal tersebut?", KindKonfirmasi},
		{"*Baik*, detail kejadian dan alamat (depan pasar) sudah kami catat.\nBoleh diinfokan nama Anda?", KindNama},
		{"*Kapan* kejadiannya terjadi?", KindTanggal},
		{"*Boleh* kirim titik koordinat atau tautan Google Maps-nya? (opsional, boleh dilewati)", KindTitikLokasi},
		{"*Silakan* kirim lampiran terkait kejadian, boleh foto atau dokumen (opsional, boleh dilewati)", KindBerkas},
		{"*Untuk* *Lampiran Berkas*, silakan kirim berkas (foto atau dokumen) langsung ya. Jika tidak ada, ketik *lewat* untuk melanjutkan", KindBerkas},
		{"*Apakah* ringkasan aduan di atas sudah sesuai untuk dikirim? Anda juga bisa ketik *batal* untuk membatalkan", KindKonfirmasi},
	}
	for _, c := range cases {
		if got := DetectQuestionKind(c.text); got != c.want {
			t.Fatalf("Detect(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
