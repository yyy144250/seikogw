package main

import (
	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
	"strings"
	"testing"
)

func TestMenuSummary(t *testing.T) {
	live := server.LiveSnapshot{Total: 1, Calls: []server.LiveCall{{Upstream: "gpt-private@example.com", Client: "private"}}}
	line := menuActivity(true, live)
	if strings.Contains(line, "private") || !strings.Contains(line, "GPT") {
		t.Fatal(line)
	}
	live.Calls[0].Upstream = "group/client-private"
	if strings.Contains(menuActivity(true, live), "private") {
		t.Fatal("leaked alias")
	}
	if strings.Contains(menuActivity(false, live), "进行中") {
		t.Fatal("stale gateway")
	}
	var m store.DayMeter
	m.Usage.Requests = 2
	if use, latest := menuDaily(m); !strings.Contains(use, "未报告") || !strings.Contains(latest, "未确认") {
		t.Fatal(use, latest)
	}
	m.Usage.Known = 1
	m.Usage.Input = 8
	m.Usage.Cached = 7
	m.Usage.Output = 2
	m.LatestOutcome = "failure"
	if use, latest := menuDaily(m); !strings.Contains(use, "10 Token") || !strings.Contains(use, "1/2") || !strings.Contains(latest, "失败") {
		t.Fatal(use, latest)
	}
}
