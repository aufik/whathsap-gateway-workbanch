package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"whatshap-gateway/internal/config"
	"whatshap-gateway/internal/model"
)

func TestOPDConclusionEngineSelection(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Kesimpulan berdasarkan rekap pengujian."}}]}`))
	}))
	defer srv.Close()
	cfg := &config.AppConfig{LLMBaseURL: srv.URL, LLMModel: "test", LLMTimeoutMs: 10000}
	e := NewEngine(cfg)
	sum := model.OverallSummary{Total: 2, Tested: 1, Cocok: 1, BelumDiuji: 1}
	text, engine, err := e.GenerateOPDConclusion(ContextWithAIEngine(context.Background(), "local"), sum)
	if err != nil || engine != "Lokal" || !strings.Contains(text, "2 pertanyaan") || calls != 0 {
		t.Fatalf("local: %q %q %v calls=%d", text, engine, err, calls)
	}
	text, engine, err = e.GenerateOPDConclusion(ContextWithAIEngine(context.Background(), "llm"), sum)
	if err != nil || engine != "LLM" || text != "Kesimpulan berdasarkan rekap pengujian." || calls != 1 {
		t.Fatalf("LLM: %q %q %v calls=%d", text, engine, err, calls)
	}
}
