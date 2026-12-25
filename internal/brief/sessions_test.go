package brief

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

func TestSessionSamplesTruncateLast(t *testing.T) {
	b, err := New("sessions", Options{Samples: true, Amounts: true})
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]SessionStats, MaxSessions)
	for i := range rows {
		rows[i] = SessionStats{
			Totals: metering.Totals{Known: 1, Requests: 2, Input: 2400, Output: 10, Cost: 0.0151, Priced: 1},
			Cache:  metering.CacheSample{Samples: 1, Read: 0, Input: 2400, Conflicts: 1},
			Model:  "sensitive-model", Purpose: "sensitive-purpose", ModelTokens: 2410, PurposeTokens: 2410,
		}
	}
	b.Sessions(rows)
	for i := range rows {
		b.SessionSample(i+1, insight.Event{ID: fmt.Sprintf("sensitive-%d", i), Status: 200})
	}
	// Inflate the final optional sample so Finish has to trim it.
	b.d.Evidence[len(b.d.Evidence)-1].Observation += strings.Repeat("字", MaxBytes)
	p, err := b.Finish()
	if err != nil || len(p.Text) > MaxBytes || len(p.JSON) > MaxBytes || !json.Valid([]byte(p.JSON)) || p.Omitted != 1 || len(p.Choices) != MaxSessions || len(p.Links) != MaxSessions-1 || p.Choices[MaxSessions-1].Key != "" {
		t.Fatal(err, p)
	}
	for _, part := range []string{p.Text, p.JSON} {
		if strings.Contains(part, "sensitive-") || strings.Contains(part, "会话 5 样本") || !strings.Contains(part, "读取 0 Token") || !strings.Contains(part, "5 次计量冲突已排除") {
			t.Fatal(part)
		}
		for n := 1; n <= MaxSessions; n++ {
			if !strings.Contains(part, fmt.Sprintf("会话 %d · ", n)) {
				t.Fatalf("missing summary %d", n)
			}
		}
	}
}

func TestSessionSummaryWithoutLeader(t *testing.T) {
	for _, tt := range []struct {
		known, input int64
		want         string
	}{
		{0, 0, "都没有上报用量"},
		{1, 0, "共 0 Token"},
		{1, 321, "共 642 Token"},
	} {
		b, err := New("sessions", Options{})
		if err != nil {
			t.Fatal(err)
		}
		row := SessionStats{Totals: metering.Totals{Requests: 1, Known: tt.known, Input: tt.input}}
		b.Sessions([]SessionStats{row, row})
		p, err := b.Finish()
		if err != nil || !strings.Contains(p.Summary, tt.want) || strings.Contains(p.Summary, "最多") {
			t.Fatal(err, p.Summary)
		}
	}
}
