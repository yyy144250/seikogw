package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

func TestAnalysisRelatedEvidence(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "review.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	journal := db.Journal()
	const secret = "demo-upstream"
	yes := true
	const path = "/v1/responses"
	at := int64(1798164000000)
	for i := range 31 {
		e := insight.Event{ID: fmt.Sprintf("local-id-%02d", i), At: at + int64(i*5000), DurationMS: 2100, Session: secret, Client: "codex-login", Provider: -2, SourceKind: "subscription", Path: path, Protocol: path, Purpose: "ordinary", Model: "demo-model", Upstream: secret, Status: 502, Failure: "HTTP 200 · 上游响应体为空", StreamRequested: &yes, StreamEnd: insight.Uncertain, Attempts: 1, Wire: &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Protocol: path, Status: 200, Effort: "high"}}}}
		if i == 30 {
			e.Status = 200
			e.Failure = ""
			e.Generation = insight.GenStop
			e.StreamEnd = insight.Completed
		}
		journal.Record(e)
	}
	journal.Close()
	d := new(Desktop)
	source := brief.Source{Kind: "request", ID: "local-id-29"}
	single, err := d.AnalysisPreview(source, brief.Options{})
	if err != nil || len(single.Keys) != 1 || len(single.Context) != 0 || strings.Contains(single.Text, "同一会话") || strings.Contains(single.JSON, "原会话进展") {
		t.Fatal(err, single)
	}
	related, err := d.AnalysisPreview(source, brief.Options{Related: true})
	if err != nil || related.Snapshot != 31 || len(related.Context) != 5 || related.Links["E4"] != "local-id-30" {
		t.Fatal(err, related)
	}
	for _, content := range []string{related.Text, related.JSON} {
		for _, want := range []string{"空内容", "成功率 3.2%", "30 次有相同", "同一会话的下一条", "正常返回", "不能确认原线路", "原会话进展", "回复正常结束 1 次", "原线路核对"} {
			if !strings.Contains(content, want) {
				t.Fatal("missing", want, content)
			}
		}
		for _, bad := range []string{secret, "demo-model", "local-id-", "已恢复"} {
			if strings.Contains(content, bad) {
				t.Fatal("unsafe evidence", bad)
			}
		}
	}
	source.Snapshot = 30
	early, err := d.AnalysisPreview(source, brief.Options{Related: true})
	if err != nil || strings.Contains(early.Text, "同一会话的下一条") || early.Snapshot != 30 || !strings.Contains(early.Text, "普通调用 0 次") {
		t.Fatal(early, err)
	}
}

func TestAnalysisRelatedSend(t *testing.T) {
	got := make(chan string, 1)
	d, _ := analysisFixture(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 {
			t.Error("missing messages")
			return
		}
		got <- req.Messages[1].Content
		io.WriteString(w, analysisGood)
	})
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	e := insight.Event{ID: "local-private", Session: "thread-private", At: 10, Client: "codex", Model: "model-private", Upstream: "upstream-private", Status: 502, FailureCode: "timeout", Attempts: 2, Route: []insight.Attempt{{Account: "first-private"}, {Account: "second-private"}}}
	j.Record(e)
	j.Close()
	src := brief.Source{Kind: "request", ID: e.ID}
	opts := brief.Options{Related: true}
	preview, err := d.AnalysisPreview(src, opts)
	if err != nil || preview.Snapshot == 0 || !strings.Contains(preview.Text, "不同账号") {
		t.Fatal(err, preview)
	}
	src.Snapshot = preview.Snapshot
	db, err = openStore()
	if err != nil {
		t.Fatal(err)
	}
	j = db.Journal()
	e.ID = "newer-private"
	e.At++
	j.Record(e)
	j.Close()
	plan, err := d.PrepareAnalysisWithLimit(src, opts, uncappedAnalysisEntry, 4096)
	if err != nil || plan.Preview.Text != preview.Text {
		t.Fatal("preview changed", err)
	}
	if _, err = d.ConfirmAnalysis(plan.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case sent := <-got:
		if sent != preview.Text || strings.Contains(sent, "private") || !strings.Contains(sent, "共 1 次请求") {
			t.Fatal("unexpected evidence sent")
		}
	default:
		t.Fatal("missing user message")
	}
}
