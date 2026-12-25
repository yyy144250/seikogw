package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestAnalysisQuestionAndSessions(t *testing.T) {
	var calls atomic.Int32
	got := make(chan string, 2)
	d, _ := analysisFixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req struct {
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 || req.Messages[0].Role != "system" || req.Messages[0].Content != analysisInstruction || req.Messages[1].Role != "user" {
			t.Error("message roles or instruction changed")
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
	ids := []string{}
	for i, k := range []string{"private-a", "private-b"} {
		e := insight.Event{ID: k, Session: k, At: int64(i + 1), Client: "codex", Upstream: "private-model", Status: 200, StreamEnd: insight.Completed, Known: true, Input: int64((i + 1) * 900)}
		j.Record(e)
		ids = append(ids, insight.SessionKey(&e))
	}
	j.Close()
	src := brief.Source{Kind: "session", Snapshot: 2, IDs: ids}
	opts := brief.Options{Question: "旧问题", Samples: true}
	previous, err := d.PrepareAnalysisWithLimit(src, opts, uncappedAnalysisEntry, 4096)
	if err != nil {
		t.Fatal(err)
	}
	opts.Question = "会话 2 多消耗在哪儿？\n只比较已知部分。"
	plan, err := d.PrepareAnalysisWithLimit(src, opts, uncappedAnalysisEntry, 4096)
	if err != nil || plan.Preview.JSON != previous.Preview.JSON || strings.Contains(plan.Instruction, opts.Question) || strings.Contains(plan.Instruction, "四行") {
		t.Fatal("invalid plan", err)
	}
	if _, err = d.ConfirmAnalysis(previous.ID); err == nil || calls.Load() != 0 {
		t.Fatal("old question was sent")
	}
	// Changing the caller's slice after preview must not swap the aliases.
	ids[0], ids[1] = ids[1], ids[0]
	if _, err = d.ConfirmAnalysis(plan.ID); err != nil || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
	select {
	case text := <-got:
		if text != plan.Preview.Text || !strings.HasPrefix(text, opts.Question+"\n") || !strings.Contains(text, "会话 2 ·") || strings.Contains(text, "private-") || strings.Contains(text, ids[0]) || strings.Contains(text, "旧问题") {
			t.Fatal("wrong question or private identifier sent")
		}
	default:
		t.Fatal("missing user message")
	}
	opts.Question = strings.Repeat("问", 401)
	if _, err = d.PrepareAnalysisWithLimit(src, opts, uncappedAnalysisEntry, 4096); err == nil || calls.Load() != 1 {
		t.Fatal("over-limit question accepted")
	}
}
