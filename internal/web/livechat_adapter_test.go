package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"whatshap-gateway/internal/ai"
	"whatshap-gateway/internal/config"
	"whatshap-gateway/internal/livechat"
)

func TestLiveChatAIContextAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name, output string
		wantErr      bool
	}{
		{"valid", `{"kind":"judul_laporan","text":"Lampu jalan mati min"}`, false},
		{"invalid JSON", "lanjut aja pak", true},
		{"unknown intent", `{"kind":"lainnya","text":"lanjut aja"}`, true},
		{"empty text", `{"kind":"nama","text":""}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Messages []struct {
						Content string `json:"content"`
					} `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					w.WriteHeader(400)
					return
				}
				if len(request.Messages) != 2 {
					t.Error("missing messages")
					w.WriteHeader(400)
					return
				}
				for _, fact := range []string{"Lampu jalan mati", "Lampu padam sejak kemarin", "2026-11-29", "Rayen", "Jl. Karya", "Pelapor:"} {
					if !strings.Contains(request.Messages[1].Content, fact) {
						t.Errorf("missing fact %q", fact)
					}
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": tc.output}}}})
			}))
			defer server.Close()
			adapter := &aiHookAdapter{engine: ai.NewEngine(&config.AppConfig{LLMBaseURL: server.URL, LLMModel: "test"})}
			in := livechat.AnswerInput{Session: livechat.Session{CategoryMode: livechat.ModeTypo, Title: "Lampu jalan mati", ReportText: "Lampu padam sejak kemarin", NamaPengadu: "Rayen", TanggalKejadian: "2026-11-29", AlamatKejadian: "Jl. Karya"}, BotContext: "Apa topik laporan Anda?", History: "Pelapor: saya mau melapor"}
			answer, err := adapter.ComposeAnswer(context.Background(), livechat.KindLainnya, in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("answer=%+v err=%v", answer, err)
			}
			if !tc.wantErr && answer.Kind != livechat.KindJudulLaporan {
				t.Fatalf("kind=%s", answer.Kind)
			}
		})
	}
}

func TestLiveChatAIHonorsLocalPreference(t *testing.T) {
	adapter := &aiHookAdapter{engine: ai.NewEngine(&config.AppConfig{LLMBaseURL: "http://127.0.0.1:1", LLMModel: "test"})}
	_, err := adapter.ComposeAnswer(ai.ContextWithAIEngine(context.Background(), "local"), livechat.KindNama, livechat.AnswerInput{})
	if err == nil || err.Error() != "LLM tidak aktif" {
		t.Fatalf("expected disabled LLM, got %v", err)
	}
}
