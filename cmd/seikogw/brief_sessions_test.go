package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestAnalysisSessionSelection(t *testing.T) {
	tempDB(t)
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	a := insight.Event{ID: "private-a", Client: "codex", Session: "private-first", At: 1, Response: "private-response", Status: 200, Known: true, Input: 100, Output: 12, Cached: 90, Priced: true, Cost: 0.023, Upstream: "private-model", Purpose: "ordinary"}
	b := insight.Event{ID: "private-b", Client: "codex", Session: "private-second", At: 2, Status: 499, SourceKind: "subscription", Failure: "private-failure"}
	c := insight.Event{ID: "private-c", Client: "codex", At: 3, Parent: a.Response, Status: 200, StreamEnd: insight.Incomplete, Known: true, Input: 300, Output: 10, Upstream: a.Upstream, Purpose: "review"}
	j.Record(a)
	j.Record(b)
	j.Record(c)
	// This anchor has its own session, despite its parent. It cannot also
	// count toward a's usage. A reported zero is not missing usage.
	z := insight.Event{ID: "private-zero", Client: "codex", Session: "private-third", Parent: a.Response, At: 4, Status: 200, Known: true}
	j.Record(z)
	// The later duplicate response would make c ambiguous in a newer view.
	j.Record(insight.Event{ID: "private-late", Session: b.Session, Response: a.Response, Client: "codex", At: 2, Status: 200, Known: true, Input: 987654})
	j.Close()
	d := new(Desktop)
	first, second, third := insight.SessionKey(&a), insight.SessionKey(&b), insight.SessionKey(&z)
	s := brief.Source{Kind: "session", IDs: []string{second, first, third}, Snapshot: 4}
	p, err := d.AnalysisPreview(s, brief.Options{})
	if err != nil || len(p.Keys) != 4 || len(p.Links) != 0 || len(p.Choices) != 0 ||
		!strings.Contains(p.Summary, "会话 2 上报的用量最多（422 Token）") {
		t.Fatal(err, p)
	}
	for _, part := range []string{p.Text, p.JSON} {
		for _, want := range []string{
			"3 个会话合计 · 4 次请求，成功 2、失败 1、取消 1", "已上报用量 3/4，共 422 Token", "占这些请求输入的 90.0%",
			"会话 1 · 1 次请求，成功 0、失败 0、取消 1", "未上报用量", "会话 2 · 2 次请求，成功 1、失败 1",
			"代码审查（310 Token）", "M1（422 Token）", "会话 3 · 1 次请求", "已上报用量 1/1，共 0 Token",
		} {
			if !strings.Contains(part, want) {
				t.Fatalf("missing %q in %s", want, part)
			}
		}
		for _, hidden := range []string{"private-", first, second, third, "987654", "0.023", "USD"} {
			if strings.Contains(part, hidden) {
				t.Fatalf("unexpected data %q", hidden)
			}
		}
	}

	opts := brief.Options{Samples: true, Amounts: true, Exclude: []string{b.ID}}
	sample, err := d.AnalysisPreview(s, opts)
	if err != nil || len(sample.Choices) != 3 || len(sample.Links) != 2 || sample.Omitted != 1 {
		t.Fatal(err, sample)
	}
	for i, id := range []string{b.ID, c.ID, z.ID} {
		choice := sample.Choices[i]
		if choice.ID != id || choice.Session != i+1 || i == 0 && choice.Key != "" || i > 0 && sample.Links[choice.Key] != id {
			t.Fatal("incorrect sample association", choice, sample.Links)
		}
	}
	for _, part := range []string{sample.Text, sample.JSON} {
		if !strings.Contains(part, "仅已计价的 1 次合计 0.023 USD") || !strings.Contains(part, "会话 2 样本") || !strings.Contains(part, "会话 3 样本") || strings.Contains(part, "会话 1 样本") || strings.Contains(part, "private-") {
			t.Fatal(part)
		}
	}
	again, err := d.AnalysisPreview(s, opts)
	if err != nil || !reflect.DeepEqual(again, sample) {
		t.Fatal("same snapshot must be repeatable", err)
	}

	for _, invalid := range []brief.Source{
		{Kind: "session", IDs: s.IDs},
		{Kind: "session", IDs: s.IDs, Snapshot: 6},
		{Kind: "session", IDs: s.IDs, Snapshot: 3},
		{Kind: "session", IDs: []string{first}, Snapshot: 4},
		{Kind: "session", IDs: []string{first, first}, Snapshot: 4},
		{Kind: "session", IDs: []string{first, ""}, Snapshot: 4},
		{Kind: "session", IDs: []string{first, "missing"}, Snapshot: 4},
		{Kind: "session", IDs: []string{first, second, third, "4", "5", "6"}, Snapshot: 4},
		{Kind: "session", ID: first, IDs: s.IDs, Snapshot: 4},
		{Kind: "request", ID: a.ID, IDs: s.IDs, Snapshot: 4},
		{Kind: "quality", IDs: s.IDs, Snapshot: 4},
		{Kind: "sessions", IDs: s.IDs, Snapshot: 4},
	} {
		if _, err := d.AnalysisPreview(invalid, opts); err == nil {
			t.Fatalf("unexpected selection accepted %+v", invalid)
		}
	}
}
