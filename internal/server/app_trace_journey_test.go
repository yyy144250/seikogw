package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openai/openai-go/v4"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/store"
	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/internal/tracehttp"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

// The agent only sees the Chat response and headers. It cannot read the
// gateway journal or use its configured prices when reporting a run.
func reviewAgentRun(t *testing.T, historyPath string) apptrace.Run {
	t.Helper()
	writer, err := store.Open(historyPath)
	if err != nil {
		t.Fatal(err)
	}
	journal := writer.Journal()
	peer := loginTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected upstream: %s %s", r.Method, r.URL.Path)
		}
		const reply = `{"id":"chatcmpl-test","model":"demo-mini","object":"chat.completion",
   "choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}],
   "usage":{"prompt_tokens":1000,"prompt_tokens_details":{"cached_tokens":400},
     "completion_tokens":100,"completion_tokens_details":{"reasoning_tokens":25},"total_tokens":1100}}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(reply)),
		}, nil
	})
	target := config.Target{URL: "https://mock.invalid", Model: "demo-mini", InputPerMillion: 3, CachePerMillion: 1, OutputPerMillion: 8}
	cfg := config.Config{GatewayKey: "gateway-test", Policy: config.Policy{Targets: []config.Target{target}}}
	gateway, _, _ := newGateway(cfg, journal, "", peer)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"demo-mini","messages":[{"role":"user","content":"review"}]}`))
	req.Header.Set("Authorization", "Bearer gateway-test")
	rec := httptest.NewRecorder()
	start := time.Now()
	gateway.ServeHTTP(rec, req)
	duration := time.Since(start).Milliseconds()
	journal.Close() // Drain the async writer before reopening the gateway database.
	res := rec.Result()
	defer res.Body.Close()
	requestID := res.Header.Get("X-Seiko-Request-ID")
	if id, err := uuid.Parse(requestID); res.StatusCode != http.StatusOK || err != nil || id.String() != requestID {
		t.Fatalf("gateway status=%d request ID=%q", res.StatusCode, requestID)
	}
	var chat openai.ChatCompletion
	if err := json.NewDecoder(res.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	u := chat.Usage
	return apptrace.Run{
		Version: apptrace.Version, Scope: apptrace.Scope{App: "review-agent", Environment: "demo"}, TraceID: "11111111111111111111111111111111",
		Name: "review", Status: "ok", StartedAt: start.UnixMilli(), DurationMS: duration,
		Spans: []apptrace.Span{{
			ID: "2222222222222222", Kind: "model", Name: "summarize", Status: "ok", DurationMS: duration,
			Model: chat.Model, Provider: "openai", RequestID: requestID,
			Usage: &apptrace.Usage{
				Input: u.PromptTokens, Output: u.CompletionTokens,
				Cached: &u.PromptTokensDetails.CachedTokens, Reasoning: &u.CompletionTokensDetails.ReasoningTokens,
			},
		}},
	}
}

func TestAppTraceGatewayCostJourney(t *testing.T) {
	dir := t.TempDir()
	historyPath := filepath.Join(dir, "history.db")
	run := reviewAgentRun(t, historyPath)
	scope := run.Scope
	traces, err := tracedb.Open(filepath.Join(dir, "traces.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer traces.Close()
	ctx := t.Context()
	key, err := traces.Register(ctx, scope, false)
	if err != nil {
		t.Fatal(err)
	}
	others := []apptrace.Scope{{App: "other", Environment: scope.Environment}, {App: scope.App, Environment: "prod"}}
	for _, other := range others {
		if _, err := traces.Register(ctx, other, false); err != nil {
			t.Fatal(err)
		}
	}
	// Different price schedules make accidental reuse or addition visible.
	price := apptrace.Price{Input: 2, Cached: 1, Output: 4}
	if err := traces.SetPrice(ctx, scope, "openai", "demo-mini", price); err != nil {
		t.Fatal(err)
	}
	collector, err := tracehttp.Start(traces, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer collector.Close()
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	client := http.Client{Timeout: 5 * time.Second}
	for _, want := range []int{http.StatusCreated, http.StatusOK} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, collector.Endpoint()+"/v1/runs", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("report returned %d, want %d", res.StatusCode, want)
		}
	}
	detail, err := traces.Run(ctx, scope, run.TraceID)
	if err != nil || len(detail.Steps) != 1 {
		t.Fatal(err, detail)
	}
	step := detail.Steps[0]
	if step.RequestID != run.Spans[0].RequestID || step.CostUSD == nil || *step.CostUSD != 0.002 {
		t.Fatal("application estimate", step)
	}
	report, err := traces.Report(ctx, tracedb.Query{Scope: scope, Days: 7})
	stats := report.Stats
	if err != nil || stats.Runs != 1 || stats.Calls != 1 || stats.Priced != 1 || stats.CostUSD != 0.002 ||
		stats.PerSuccessUSD == nil || *stats.PerSuccessUSD != 0.002 || len(report.Rows) != 1 || report.Rows[0].TraceID != run.TraceID {
		t.Fatal("application report", err, report)
	}
	history, err := store.Open(historyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer history.Close()
	activity, err := history.Activity(store.ActivityQuery{ID: step.RequestID})
	if err != nil || activity.Count != 1 || len(activity.Rows) != 1 || activity.Totals.Cost != 0.003 {
		t.Fatal("gateway estimate", err, activity)
	}
	event := activity.Rows[0]
	if event.Input != stats.Input || event.Cached != stats.Cached || event.Output != stats.Output || event.Reasoning != stats.Reasoning {
		t.Fatal("usage mismatch", event, stats)
	}
	if event.ID != step.RequestID || event.Model != step.Model || event.Input != 1000 || event.Cached != 400 || event.Output != 100 || event.Reasoning != 25 {
		t.Fatal("gateway metering", event)
	}
	for _, other := range others {
		otherReport, err := traces.Report(ctx, tracedb.Query{Scope: other, Days: 7})
		if err != nil || otherReport.Stats.Runs != 0 || otherReport.Stats.Calls != 0 || otherReport.Stats.CostUSD != 0 || len(otherReport.Rows) != 0 {
			t.Fatal("cross-scope report", other, err, otherReport)
		}
		if _, err := traces.Run(ctx, other, run.TraceID); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("cross-scope lookup", other, err)
		}
	}
}
